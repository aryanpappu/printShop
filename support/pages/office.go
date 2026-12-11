package pages

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf16"
)

// Office content types customers may upload as documents. They are converted
// to PDF before they print (see support/office), so they need no page count
// at upload time.
const (
	DOCX = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	PPTX = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	DOC  = "application/msword"
	PPT  = "application/vnd.ms-powerpoint"
	ODT  = "application/vnd.oasis.opendocument.text"
	ODP  = "application/vnd.oasis.opendocument.presentation"
)

// OfficeTypes maps each office content type to the extension LibreOffice
// needs on the file it converts.
var OfficeTypes = map[string]string{
	DOCX: ".docx",
	PPTX: ".pptx",
	DOC:  ".doc",
	PPT:  ".ppt",
	ODT:  ".odt",
	ODP:  ".odp",
}

// Limits on what an office file may unpack to. A .docx or .pptx is a ZIP
// archive; a small archive that inflates to gigabytes (a "zip bomb") would
// fill the disk or the converter's memory.
const (
	// MaxUnpackedBytes is the most an office file may hold uncompressed.
	MaxUnpackedBytes = 256 << 20
	// MaxArchiveEntries is the most files an office archive may hold. Real
	// documents have tens to a few thousand (one per slide, image, chart).
	MaxArchiveEntries = 10_000
)

// ErrTooLarge means an office file unpacks to more than MaxUnpackedBytes
// or holds more than MaxArchiveEntries files.
var ErrTooLarge = errors.New("pages: the office file unpacks to too much data")

var (
	zipMagic = []byte("PK\x03\x04")
	oleMagic = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}
)

// DetectOffice reads a file's bytes and returns its office content type
// (one of [OfficeTypes]), or [ErrUnsupported] when it isn't a Word,
// PowerPoint or OpenDocument text or presentation file. It never trusts the
// file name. A ZIP-based file must also unpack, with valid checksums, to at
// most [MaxUnpackedBytes], so what the converter later reads is known to be
// bounded.
func DetectOffice(ctx context.Context, path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("pages: open: %w", err)
	}
	defer file.Close()

	head := make([]byte, 8)
	if _, err := io.ReadFull(file, head); err != nil {
		return "", ErrUnsupported
	}

	switch {
	case bytes.HasPrefix(head, zipMagic):
		info, err := file.Stat()
		if err != nil {
			return "", fmt.Errorf("pages: stat: %w", err)
		}

		// Unpacking takes a parsing slot, as reading a PDF does.
		release, err := acquire(ctx)
		if err != nil {
			return "", err
		}
		defer release()

		return detectZip(file, info.Size())
	case bytes.Equal(head, oleMagic):
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return "", fmt.Errorf("pages: rewind: %w", err)
		}

		return detectOLE(file)
	default:
		return "", ErrUnsupported
	}
}

// detectZip tells a .docx, .pptx, .odt or .odp apart by the parts it holds,
// then unpacks every part to check the archive.
func detectZip(file io.ReaderAt, size int64) (string, error) {
	archive, err := zip.NewReader(file, size)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	if len(archive.File) > MaxArchiveEntries {
		return "", fmt.Errorf("%w: %d entries", ErrTooLarge, len(archive.File))
	}

	parts := make(map[string]*zip.File, len(archive.File))
	declared := uint64(0)
	for _, entry := range archive.File {
		parts[entry.Name] = entry
		declared += entry.UncompressedSize64
		if declared > MaxUnpackedBytes {
			return "", fmt.Errorf("%w: it declares more than %d bytes", ErrTooLarge, MaxUnpackedBytes)
		}
	}

	contentType := ""
	_, hasTypes := parts["[Content_Types].xml"]
	switch {
	case hasTypes && parts["word/document.xml"] != nil:
		contentType = DOCX
	case hasTypes && parts["ppt/presentation.xml"] != nil:
		contentType = PPTX
	case parts["mimetype"] != nil:
		mimetype, err := readSmall(parts["mimetype"], 100)
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrUnsupported, err)
		}
		switch strings.TrimSpace(mimetype) {
		case ODT:
			contentType = ODT
		case ODP:
			contentType = ODP
		}
	}
	if contentType == "" {
		return "", ErrUnsupported
	}

	// Go checks each part's CRC and that it inflates to exactly the size
	// its header declares, so the declared total checked above is what the
	// archive really holds.
	unpacked := int64(0)
	for _, entry := range archive.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		part, err := entry.Open()
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrUnsupported, err)
		}
		n, err := io.Copy(io.Discard, io.LimitReader(part, MaxUnpackedBytes-unpacked+1))
		_ = part.Close()
		unpacked += n
		if unpacked > MaxUnpackedBytes {
			return "", fmt.Errorf("%w: more than %d bytes", ErrTooLarge, MaxUnpackedBytes)
		}
		if err != nil {
			return "", fmt.Errorf("%w: %s: %v", ErrUnsupported, entry.Name, err)
		}
	}

	return contentType, nil
}

func readSmall(entry *zip.File, limit int64) (string, error) {
	part, err := entry.Open()
	if err != nil {
		return "", err
	}
	defer part.Close()

	data, err := io.ReadAll(io.LimitReader(part, limit))

	return string(data), err
}

// detectOLE tells a legacy .doc from a .ppt by the stream that holds the
// document, whose name is stored in UTF-16 in the compound file's directory.
// Other compound files (Excel sheets, Outlook messages, password-protected
// .docx files) have neither and are refused.
func detectOLE(file io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(file, MaxUnpackedBytes))
	if err != nil {
		return "", fmt.Errorf("pages: read: %w", err)
	}

	switch {
	case bytes.Contains(data, utf16Name("WordDocument")):
		return DOC, nil
	case bytes.Contains(data, utf16Name("PowerPoint Document")):
		return PPT, nil
	default:
		return "", ErrUnsupported
	}
}

func utf16Name(name string) []byte {
	units := utf16.Encode([]rune(name))
	out := make([]byte, 0, 2*len(units))
	for _, unit := range units {
		out = append(out, byte(unit), byte(unit>>8))
	}

	return out
}
