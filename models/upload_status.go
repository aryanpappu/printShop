package models

import "app/support/pages"

// UploadStatus says whether an upload can be printed yet.
type UploadStatus string

const (
	// UploadReady files can go on an order.
	UploadReady UploadStatus = "ready"
	// UploadConverting is a Word or PowerPoint file waiting for the queue
	// worker to turn it into a PDF.
	UploadConverting UploadStatus = "converting"
	// UploadFailed is an office file that couldn't be converted.
	UploadFailed UploadStatus = "failed"
)

// IsReady reports whether the upload can be printed. Rows written before
// conversions existed have no status in memory until reloaded, so an empty
// status counts as ready too.
func (u Upload) IsReady() bool {
	return u.Status == UploadReady || u.Status == ""
}

// PrintPath is the stored file staff print: the converted PDF of an office
// file, or the file as it was sent.
func (u Upload) PrintPath() string {
	if u.PDFPath != nil && *u.PDFPath != "" {
		return *u.PDFPath
	}

	return u.Path
}

// PrintContentType is the content type of [Upload.PrintPath].
func (u Upload) PrintContentType() string {
	if u.PDFPath != nil && *u.PDFPath != "" {
		return "application/pdf"
	}

	return u.ContentType
}

// IsConverted reports whether the upload is an office file with a stored PDF.
func (u Upload) IsConverted() bool {
	return u.PDFPath != nil && *u.PDFPath != ""
}

// IsOffice reports whether the customer sent a Word, PowerPoint or
// OpenDocument file, converted or not.
func (u Upload) IsOffice() bool {
	_, ok := pages.OfficeTypes[u.ContentType]

	return ok
}

// StoredPaths lists every file kept for the upload, for the retention job.
func (u Upload) StoredPaths() []string {
	paths := []string{u.Path}
	if u.IsConverted() {
		paths = append(paths, *u.PDFPath)
	}

	return paths
}

// PrintDownloadName is the name staff save the printable file under: the
// customer's name for it with a .pdf extension when it was converted.
func (u Upload) PrintDownloadName() string {
	if !u.IsConverted() {
		return u.DownloadName()
	}
	printable := u
	printable.ContentType = "application/pdf"

	return printable.DownloadName()
}

// UploadExtension is the extension a file of the content type is saved
// with, such as ".docx", or "" for a type uploads don't accept.
func UploadExtension(contentType string) string {
	return uploadExtensions[contentType]
}
