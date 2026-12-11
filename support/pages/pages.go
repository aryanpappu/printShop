// Package pages counts the printable pages in an uploaded file.
package pages

import (
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	_ "golang.org/x/image/webp"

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
		if err := checkImage(path, contentType); err != nil {
			return 0, "", err
		}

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

// MaxImagePixels keeps a photo's decoded size printable and stops tiny files
// that claim to be enormous images (decompression bombs).
const MaxImagePixels = 100_000_000

// imageFormats maps an accepted photo type to the decoder that must read it.
var imageFormats = map[string]string{
	"image/jpeg": "jpeg",
	"image/png":  "png",
	"image/webp": "webp",
}

// checkImage reads a photo's header with Go's own decoders, so a file whose
// first bytes only look like an image, or that is a different kind of image
// than its type says, is rejected before it is stored.
func checkImage(path, contentType string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("pages: open: %w", err)
	}
	defer file.Close()

	cfg, format, err := image.DecodeConfig(file)
	if err != nil {
		return fmt.Errorf("pages: read image: %w", err)
	}
	if format != imageFormats[contentType] {
		return fmt.Errorf("pages: the file is %s data but was detected as %s", format, contentType)
	}
	if cfg.Width < 1 || cfg.Height < 1 || int64(cfg.Width)*int64(cfg.Height) > MaxImagePixels {
		return fmt.Errorf("pages: the image is %dx%d pixels", cfg.Width, cfg.Height)
	}

	return nil
}
