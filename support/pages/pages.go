// Package pages counts the printable pages in an uploaded file.
package pages

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

type Kind string

const (
	Document Kind = "document"
	Photo    Kind = "photo"
)

// Accepted lists the content types customers may upload, by what the file's
// bytes say it is.
var Accepted = map[string]Kind{
	"application/pdf": Document,
	"image/jpeg":      Photo,
	"image/png":       Photo,
	"image/webp":      Photo,
}

var ErrUnsupported = errors.New("pages: unsupported file type")

// MaxPages guards against files that would tie up the printer for hours...
const MaxPages = 2000

// Count returns how many pages a file prints: a PDF's page count, or one page
// for a photo.
func Count(ctx context.Context, path, contentType string) (int64, Kind, error) {
	kind, ok := Accepted[contentType]
	if !ok {
		return 0, "", ErrUnsupported
	}

	if kind == Photo {
		return 1, Photo, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return 0, "", fmt.Errorf("pages: open: %w", err)
	}
	defer file.Close()

	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed

	count, err := api.PageCount(ctx, file, conf)
	if err != nil {
		return 0, "", fmt.Errorf("pages: read pdf: %w", err)
	}
	if count < 1 {
		return 0, "", fmt.Errorf("pages: the pdf has no pages")
	}
	if count > MaxPages {
		return 0, "", fmt.Errorf("pages: the pdf has %d pages, more than %d", count, MaxPages)
	}

	return int64(count), Document, nil
}
