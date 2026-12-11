package models

import (
	"path/filepath"
	"strings"
)

// uploadExtensions maps each accepted content type, as detected from the
// file's bytes, to the extension its download gets.
var uploadExtensions = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	// Office files as the customer sent them (see pages.OfficeTypes).
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   ".docx",
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": ".pptx",
	"application/msword":                              ".doc",
	"application/vnd.ms-powerpoint":                   ".ppt",
	"application/vnd.oasis.opendocument.text":         ".odt",
	"application/vnd.oasis.opendocument.presentation": ".odp",
}

// DownloadName is the name staff save the file under: the customer's name
// for it, without the extension they gave, plus the extension of what the
// file really is. A PDF named "invoice.pdf.bat" downloads as "invoice.pdf",
// so a double-click on the counter PC opens a PDF reader, never a script.
func (u Upload) DownloadName() string {
	ext, ok := uploadExtensions[u.ContentType]
	if !ok {
		ext = ".bin"
	}

	base := filepath.Base(strings.ReplaceAll(u.OriginalName, `\`, "/"))
	base = strings.TrimSuffix(base, filepath.Ext(base))
	if strings.EqualFold(filepath.Ext(base), ext) || (ext == ".jpg" && strings.EqualFold(filepath.Ext(base), ".jpeg")) {
		base = strings.TrimSuffix(base, filepath.Ext(base))
	}
	base = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}

		return r
	}, base)
	base = strings.Trim(base, ". ")
	if base == "" {
		base = "file"
	}

	return base + ext
}
