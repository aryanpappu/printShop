// Package pages counts the printable pages in an uploaded file.
package pages

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"regexp"
	"strconv"
	"time"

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

// pdfcpu would otherwise write a config directory under the user's home on
// first use (and stop the process if it can't), which a read-only container
// doesn't allow. Counting pages needs none of it.
func init() {
	api.DisableConfigDir()
}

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

	if err := checkObjects(file); err != nil {
		return 0, "", err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return 0, "", fmt.Errorf("pages: rewind: %w", err)
	}

	release, err := acquire(ctx)
	if err != nil {
		return 0, "", err
	}
	defer release()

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

// MaxConcurrentPDFs is how many PDFs are parsed at the same time. Parsing a
// PDF can take far more memory than the file's size, so the rest wait their
// turn instead of running the server out of memory together.
const MaxConcurrentPDFs = 2

// MaxWait is how long an upload waits for a free parsing slot before it is
// turned away with [ErrBusy].
var MaxWait = 30 * time.Second

// ErrBusy means every parsing slot stayed taken for [MaxWait].
var ErrBusy = errors.New("pages: too many files are being read right now")

var slots = make(chan struct{}, MaxConcurrentPDFs)

func acquire(ctx context.Context) (func(), error) {
	timer := time.NewTimer(MaxWait)
	defer timer.Stop()

	select {
	case slots <- struct{}{}:
		return func() { <-slots }, nil
	case <-timer.C:
		return nil, ErrBusy
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// MaxObjects is the most objects a PDF may hold. A real 2,000-page document
// has a few tens of thousands; a file with hundreds of thousands of tiny
// objects is built to exhaust the parser's memory.
const MaxObjects = 100_000

// ErrTooComplex means a PDF holds more objects than [MaxObjects].
var ErrTooComplex = errors.New("pages: the pdf has too many objects")

var (
	objectStreamCount = regexp.MustCompile(`/Type\s*/ObjStm[^>]{0,200}?/N\s+(\d{1,12})|/N\s+(\d{1,12})[^>]{0,200}?/Type\s*/ObjStm`)
	xrefSize          = regexp.MustCompile(`/Size\s+(\d{1,12})`)
	endObject         = []byte("endobj")
)

// checkObjects scans a PDF's bytes, without parsing it, for how many
// objects it declares: the objects written out (each ends with "endobj"),
// the objects packed into object streams (their /N), and the largest
// cross-reference /Size. Any of them over [MaxObjects] rejects the file
// before the parser allocates anything for it.
func checkObjects(file io.Reader) error {
	const chunk = 1 << 20
	const overlap = 512

	buf := make([]byte, chunk+overlap)
	carried := 0
	objects, packed := 0, 0

	for {
		n, err := io.ReadFull(file, buf[carried:])
		window := buf[:carried+n]
		// A match that ends inside the carried-over bytes was already
		// counted in the previous window.
		fresh := func(end int) bool { return end > carried }

		for i := 0; ; {
			at := bytes.Index(window[i:], endObject)
			if at < 0 {
				break
			}
			if fresh(i + at + len(endObject)) {
				objects++
			}
			i += at + len(endObject)
		}
		for _, m := range objectStreamCount.FindAllSubmatchIndex(window, -1) {
			if !fresh(m[1]) {
				continue
			}
			packed += atoiMatch(window, m[2], m[3]) + atoiMatch(window, m[4], m[5])
		}
		for _, m := range xrefSize.FindAllSubmatchIndex(window, -1) {
			if size := atoiMatch(window, m[2], m[3]); size > MaxObjects {
				return fmt.Errorf("%w: its cross-reference table has %d entries", ErrTooComplex, size)
			}
		}
		if objects+packed > MaxObjects {
			return fmt.Errorf("%w: more than %d", ErrTooComplex, MaxObjects)
		}

		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("pages: read pdf: %w", err)
		}

		carried = min(overlap, len(window))
		copy(buf, window[len(window)-carried:])
	}
}

func atoiMatch(b []byte, start, end int) int {
	if start < 0 {
		return 0
	}
	n, err := strconv.Atoi(string(b[start:end]))
	if err != nil {
		return MaxObjects + 1
	}

	return n
}
