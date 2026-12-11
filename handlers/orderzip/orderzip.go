// Package orderzip sends all of an order's files in one ZIP, so staff at the
// counter download a whole job with one tap.
package orderzip

import (
	"archive/zip"
	"cmp"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/handlers/shoporders"
	"app/models"
)

// extensions names a file by what its bytes are, never by the name the
// customer sent, so nothing in the ZIP runs when double-clicked.
var extensions = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
}

// Entry is one file in the ZIP.
type Entry struct {
	Name string
	Path string
}

// Show streams the order's files that are still stored. Files the retention
// job has deleted are left out and listed in a short note inside the ZIP.
func Show(r *web.Request) *web.Response {
	order, err := shoporders.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.OrderItem]().With("upload").WhereEq("order_id", order.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(items) == 0 {
		return web.Abortf(http.StatusNotFound, "This order has no files.")
	}

	entries, missing := Entries(items)
	if len(entries) == 0 {
		return web.Abortf(http.StatusGone, "This order's files were deleted after it was finished, as Chhapo keeps customers' files only for a few days. Ask the customer to send them again.")
	}

	disk := storage.Use("local")
	modified := order.CreatedAt

	return web.StreamDownload("order-"+order.Code+".zip", func(w io.Writer) error {
		archive := zip.NewWriter(w)
		for _, entry := range entries {
			file, err := disk.ReadStream(r, entry.Path)
			if err != nil {
				// A file gone from the disk without being marked purged is
				// listed in the note rather than cutting the download short.
				slog.WarnContext(r, "Order file missing from storage.", "order", order.ID, "error", err)
				missing = append(missing, entry.Name)

				continue
			}
			err = add(archive, file, entry.Name, modified)
			_ = file.Close()
			if err != nil {
				return err
			}
		}

		if len(missing) > 0 {
			note, err := archive.CreateHeader(&zip.FileHeader{Name: "MISSING FILES.txt", Method: zip.Deflate, Modified: modified})
			if err != nil {
				return err
			}
			text := "These files were deleted after the order was finished and are not in this ZIP:\r\n\r\n" +
				strings.Join(missing, "\r\n") + "\r\n"
			if _, err := io.WriteString(note, text); err != nil {
				return err
			}
		}

		return archive.Close()
	}).WithHeader("Cache-Control", "no-store")
}

func add(archive *zip.Writer, file io.Reader, name string, modified time.Time) error {
	// PDFs and photos are already compressed, so storing them is as small and
	// much faster on the shop's server.
	out, err := archive.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store, Modified: modified})
	if err != nil {
		return err
	}
	_, err = io.Copy(out, file)

	return err
}

// Entries names each stored file of an order in the ZIP: documents numbered
// in the order the customer added them, then the photo-sheet photos. It
// returns the names of files that are no longer stored separately.
func Entries(items []models.OrderItem) ([]Entry, []string) {
	items = slices.Clone(items)
	slices.SortFunc(items, func(a, b models.OrderItem) int { return cmp.Compare(a.ID, b.ID) })

	entries := []Entry{}
	missing := []string{}
	document, photo := 0, 0
	for _, item := range items {
		if item.Upload == nil {
			continue
		}

		ext := cmp.Or(extensions[item.Upload.ContentType], ".bin")
		var name string
		if item.Kind == models.CollagePhoto {
			photo++
			name = fmt.Sprintf("photo-sheet/photo-%02d%s", photo, ext)
		} else {
			document++
			name = fmt.Sprintf("%02d %s%s", document, SafeBaseName(item.Upload.OriginalName), ext)
		}

		if item.Upload.PurgedAt != nil {
			missing = append(missing, name)
			continue
		}
		entries = append(entries, Entry{Name: name, Path: item.Upload.Path})
	}

	return entries, missing
}

// SafeBaseName keeps the readable part of a customer's file name: letters,
// digits, spaces, dots, dashes and underscores, without its own extension or
// any folder, at most 60 characters.
func SafeBaseName(name string) string {
	name = path.Base(strings.ReplaceAll(name, `\`, "/"))
	name = strings.TrimSuffix(name, path.Ext(name))

	var b strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsLetter(r), unicode.IsMark(r), unicode.IsDigit(r), r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ', r == '.':
			b.WriteRune(r)
		default:
			b.WriteRune('_')
		}
	}

	safe := strings.Trim(strings.Join(strings.Fields(b.String()), " "), ". _-")
	if runes := []rune(safe); len(runes) > 60 {
		safe = strings.TrimRight(string(runes[:60]), ". _-")
	}

	return cmp.Or(safe, "file")
}
