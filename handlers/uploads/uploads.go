package uploads

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/diskspace"
	"app/support/files"
	"app/support/i18n"
	"app/support/pages"
)

// MaxKilobytes is the largest file a customer may upload...
const MaxKilobytes = 25 * 1024

// MaxNameLength is how long a file name may be: the uploads.original_name
// column holds 255 characters.
const MaxNameLength = 255

type StoreUpload struct {
	File *web.Upload `json:"file"`
}

func (f *StoreUpload) Rules() validation.Rules {
	return validation.For(f,
		// What the file is gets checked by its bytes in Store (see
		// detect), which also knows Word and PowerPoint files.
		rule.Field(&f.File, rule.Required, rule.Max(MaxKilobytes)),
	)
}

// Store keeps one file a customer picked and reports how many pages it prints,
// so the order page can show a price before the order is placed.
func Store(r *web.Request) *web.Response {
	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return web.Fail(err)
	}
	if !shop.IsAcceptingOrders() {
		return web.Invalid("file", "This shop isn't taking online orders right now.")
	}

	return Keep(r, shop, FromCustomer)
}

// Sender says who sends a file, which decides the daily quotas it counts
// against.
type Sender int

const (
	// FromCustomer counts against the sender's address and the shop.
	FromCustomer Sender = iota
	// FromStaff counts only against the shop: the counter sends every
	// walk-in's files from one address, which would soon use up an
	// address's quota.
	FromStaff
)

// Keep stores the request's file for the shop and answers with the new
// upload. Callers decide who may upload: customers while the shop takes
// online orders (Store), and the shop's own staff at the counter.
func Keep(r *web.Request, shop models.Shop, sender Sender) *web.Response {
	form, err := r.Validate[StoreUpload]()
	if err != nil {
		return web.Fail(err)
	}

	if !enoughDiskSpace(r) {
		return unavailable(i18n.T(r, "The shop can't take more files right now. Please try again later or bring the file to the counter."))
	}

	release, err := reserveQuota(r, shop, sender, form.File.Size)
	if err != nil {
		return web.Fail(err)
	}
	if release == nil {
		return web.Invalid("file", "Too many files have been sent today. Please bring the rest to the counter, or try again tomorrow.")
	}

	contentType := form.File.ContentType()
	status := models.UploadReady
	count, kind, err := int64(0), pages.Kind(""), error(nil)
	if _, printable := pages.Accepted[contentType]; printable {
		count, kind, err = pages.Count(r, form.File.Path(), contentType)
	} else {
		contentType, err = pages.DetectOffice(r, form.File.Path())
		kind, status = pages.Document, models.UploadConverting
		if err == nil && !OfficeAccepted(r) {
			release()

			return web.Invalid("file", officeRefused(r))
		}
	}
	if errors.Is(err, pages.ErrBusy) {
		release()

		return unavailable(i18n.T(r, "The shop is busy reading other files. Please tap Retry in a few seconds."))
	}
	if errors.Is(err, pages.ErrUnsupported) {
		release()

		return web.Invalid("file", unsupported(r))
	}
	if errors.Is(err, pages.ErrTooLarge) {
		release()

		return web.Invalid("file", "This file holds too much to print here. Please save it as a PDF and upload that.")
	}
	if err != nil {
		release()

		return web.Invalid("file", "We couldn't read this file. Please upload a PDF, JPG, PNG or WebP that isn't password protected.")
	}

	disk := files.Disk(r)
	path, err := form.File.Store(r, disk, fmt.Sprintf("uploads/%d", shop.ID))
	if err != nil {
		release()

		return web.Fail(err)
	}

	upload := models.Upload{
		ShopID:       shop.ID,
		OriginalName: CleanName(form.File.Name),
		Path:         path,
		ContentType:  contentType,
		SizeBytes:    form.File.Size,
		PageCount:    count,
		Kind:         kind,
		Status:       status,
	}
	if err := model.Create(r, &upload); err != nil {
		release()
		// No row points at the stored file, so the retention job would never
		// find it.
		if deleteErr := disk.Delete(r, path); deleteErr != nil {
			slog.WarnContext(r, "Couldn't delete the file of an upload that failed to save.", "shop", shop.ID, "error", deleteErr)
		}

		return web.Fail(err)
	}

	if status == models.UploadConverting {
		upload, err = startConversion(r, upload)
		if err != nil {
			return web.Fail(err)
		}
	}

	return web.Created(localized(r, upload))
}

// CleanName keeps a file name short enough to store and free of control
// characters and path separators. Staff downloads don't use it as is (see
// handlers/orderfiles), but the queue shows it.
func CleanName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r == '/' || r == '\\' || r == utf8.RuneError {
			return -1
		}

		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" {
		name = "file"
	}
	if utf8.RuneCountInString(name) <= MaxNameLength {
		return name
	}

	// Keep the extension the customer sees, and cut the rest.
	ext := filepath.Ext(name)
	if utf8.RuneCountInString(ext) > 16 {
		ext = ""
	}
	base := []rune(strings.TrimSuffix(name, ext))

	return string(base[:MaxNameLength-utf8.RuneCountInString(ext)]) + ext
}

// reserveQuota counts size against the shop's daily limit and, for
// customers, their address's. It returns nil, with no error, when a limit
// would be passed, and otherwise a function that gives the bytes back if the
// upload fails.
func reserveQuota(r *web.Request, shop models.Shop, sender Sender, size int64) (func(), error) {
	limits := services.From(r).Uploads
	day := date.Now(r).UTC().Format(time.DateOnly)
	store := cache.From(r)

	buckets := []struct {
		key   string
		limit int64
	}{
		{"uploads:bytes:ip:" + r.IP() + ":" + day, limits.IPDailyBytes},
		{"uploads:bytes:shop:" + strconv.FormatInt(shop.ID, 10) + ":" + day, limits.ShopDailyBytes},
	}
	if sender == FromStaff {
		buckets = buckets[1:]
	}

	taken := []string{}
	release := func() {
		for _, key := range taken {
			if _, _, err := store.Increment(r, key, -size); err != nil {
				slog.WarnContext(r, "Couldn't return an upload's bytes to its quota.", "error", err)
			}
		}
	}

	for _, bucket := range buckets {
		if bucket.limit <= 0 {
			continue
		}
		total, err := store.IncrementOrAdd(r, bucket.key, size, 25*time.Hour)
		if err != nil {
			release()

			return nil, err
		}
		taken = append(taken, bucket.key)
		if total > bucket.limit {
			release()
			slog.WarnContext(r, "Upload refused: daily quota reached.", "shop", shop.ID, "quota", strings.SplitN(bucket.key, ":", 4)[2])

			return nil, nil
		}
	}

	return release, nil
}

// enoughDiskSpace reports whether the local disk has more free space than
// UPLOAD_MIN_FREE_MB. When the free space can't be read, or files are kept
// on S3 (FILESYSTEM_DISK=s3), uploads go ahead.
func enoughDiskSpace(r *web.Request) bool {
	minimum := services.From(r).Uploads.MinFreeBytes
	if minimum <= 0 {
		return true
	}

	cfg := config.From(r)
	local, ok := cfg.Filesystems.Disks[cfg.Filesystems.Default].(config.LocalDisk)
	if !ok {
		return true
	}
	root := local.Root
	if !filepath.IsAbs(root) {
		root = filepath.Join(cfg.App.BasePath, root)
	}

	free, err := diskspace.Free(root)
	if err != nil {
		return true
	}
	if free < uint64(minimum) {
		slog.ErrorContext(r, "Uploads refused: the disk is almost full.", "free_bytes", free, "minimum_bytes", minimum)

		return false
	}

	return true
}

// localized translates why an upload failed (stored in English) into the
// language of the request's messages.
func localized(r *web.Request, upload models.Upload) models.Upload {
	if upload.Failure != nil {
		upload.Failure = new(i18n.T(r, *upload.Failure))
	}

	return upload
}

// unavailable answers 503 with the message on the file, as the order page
// shows it.
func unavailable(message string) *web.Response {
	return web.JSON(map[string]any{
		"message": message,
		"errors":  map[string][]string{"file": {message}},
	}).WithStatus(http.StatusServiceUnavailable).WithHeader("Retry-After", "10")
}
