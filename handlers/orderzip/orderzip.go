// Package orderzip sends all of an order's files in one ZIP, so staff at the
// counter download a whole job with one tap.
package orderzip

import (
	"archive/zip"
	"bytes"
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
	"go.laravel.com/web"

	"app/handlers/ppsheets"
	"app/handlers/shoporders"
	"app/models"
	"app/support/files"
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
	// PPSheet is set for a passport-size photo sheet, whose print-ready PDF
	// is made from the photo as the ZIP is written (Path is the photo).
	PPSheet *models.OrderItem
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

	disk := files.Disk(r)
	modified := order.CreatedAt

	return web.StreamDownload("order-"+order.Code+".zip", func(w io.Writer) error {
		archive := zip.NewWriter(w)
		for _, entry := range entries {
			if entry.PPSheet != nil {
				pdf, err := ppsheets.Render(r, order, *entry.PPSheet)
				if err != nil {
					slog.WarnContext(r, "Couldn't lay out a PP photo sheet.", "order", order.ID, "error", err)
					missing = append(missing, entry.Name)

					continue
				}
				if err := add(archive, bytes.NewReader(pdf), entry.Name, modified); err != nil {
					return err
				}

				continue
			}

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

		if settings := PrintSettings(items); settings != "" {
			note, err := archive.CreateHeader(&zip.FileHeader{Name: "PRINT SETTINGS.txt", Method: zip.Deflate, Modified: modified})
			if err != nil {
				return err
			}
			if _, err := io.WriteString(note, settings); err != nil {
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
// in the order the customer added them, then the photo-sheet photos. A Word
// or PowerPoint file is in the ZIP as the PDF it was converted to, which is
// what prints, with the file the customer sent under originals/. A PP photo
// sheet is its print-ready PDF. It returns the names of files that are no
// longer stored separately.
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
		var name, original string
		switch item.Kind {
		case models.CollagePhoto:
			photo++
			name = fmt.Sprintf("photo-sheet/photo-%02d%s", photo, ext)
		case models.PPPhoto:
			name = fmt.Sprintf("pp-photos/pp-photos-%dx%d.pdf", ppPerSheet(item), item.Copies)
		default:
			document++
			base := fmt.Sprintf("%02d %s", document, SafeBaseName(item.Upload.OriginalName))
			name = base + ext
			if item.Upload.IsConverted() {
				name = base + ".pdf"
				original = "originals/" + base + cmp.Or(models.UploadExtension(item.Upload.ContentType), ".bin")
			}
		}

		if item.Upload.PurgedAt != nil {
			missing = append(missing, name)
			continue
		}
		switch {
		case item.Kind == models.PPPhoto:
			entries = append(entries, Entry{Name: name, Path: item.Upload.Path, PPSheet: &item})
		case original != "":
			entries = append(entries, Entry{Name: name, Path: item.Upload.PrintPath()}, Entry{Name: original, Path: item.Upload.Path})
		default:
			entries = append(entries, Entry{Name: name, Path: item.Upload.Path})
		}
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

func ppPerSheet(item models.OrderItem) int64 {
	if item.PhotosPerSheet == nil {
		return 8
	}

	return *item.PhotosPerSheet
}

// PrintSettings lists how to print each document, numbered as in the ZIP,
// so staff working from the ZIP alone print the right pages. It's empty for
// an order with no documents.
func PrintSettings(items []models.OrderItem) string {
	items = slices.Clone(items)
	slices.SortFunc(items, func(a, b models.OrderItem) int { return cmp.Compare(a.ID, b.ID) })

	var b strings.Builder
	document := 0
	for _, item := range items {
		if item.Upload == nil || item.Kind == models.CollagePhoto || item.Kind == models.PPPhoto {
			continue
		}
		document++

		pages := "all pages"
		if item.PageRange != nil && *item.PageRange != "" {
			pages = "pages " + *item.PageRange
		}
		colour := "black & white"
		if item.ColorMode == "COLOR" {
			colour = "colour"
		}
		sides := "single-sided"
		if item.Sides == "DOUBLE" {
			sides = "double-sided"
		}
		binding := "no binding"
		if item.Binding != "" && item.Binding != "NONE" {
			binding = strings.ToLower(string(item.Binding)) + " binding"
		}

		fmt.Fprintf(&b, "%02d %s\r\n   Print: %s (%d page(s)), %d cop(ies), %s, %s, %s\r\n\r\n",
			document, SafeBaseName(item.Upload.OriginalName), pages, item.PageCount, item.Copies, colour, sides, binding)
	}
	for _, item := range items {
		if item.Kind == models.PPPhoto {
			fmt.Fprintf(&b, "Passport-size photos: %d per A4 sheet, %d sheet(s), print at 100%% (actual size) and cut on the marks\r\n\r\n",
				ppPerSheet(item), item.Copies)
		}
	}
	if b.Len() == 0 {
		return ""
	}

	return "How to print each file in this ZIP:\r\n\r\n" + b.String()
}
