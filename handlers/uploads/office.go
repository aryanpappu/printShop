package uploads

import (
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/services"
	"app/support/files"
	"app/support/office"
)

// StaleConversion is how long an upload may stay converting before the
// order page is told it failed (the queue worker may be down).
const StaleConversion = 15 * time.Minute

// OfficeAccepted reports whether the shop's server takes Word and
// PowerPoint files: OFFICE_CONVERSION is on and LibreOffice is installed.
func OfficeAccepted(r *web.Request) bool {
	settings := services.From(r).Office

	return settings.Enabled && office.Converter{Binary: settings.Binary}.Available()
}

func officeRefused(r *web.Request) string {
	if services.From(r).Office.Enabled {
		slog.ErrorContext(r, "An office file was refused because LibreOffice isn't installed. Install it, set SOFFICE_PATH, or set OFFICE_CONVERSION=false.")
	}

	return "This shop can't open Word or PowerPoint files. Please save the file as a PDF and upload that."
}

func unsupported(r *web.Request) string {
	if OfficeAccepted(r) {
		return "This type of file can't be printed here. Please choose a PDF, Word or PowerPoint file, or a JPG, PNG or WebP photo."
	}

	return "This type of file can't be printed here. Please choose a PDF, JPG, PNG or WebP."
}

// startConversion queues the PDF conversion of an office upload and returns
// the upload as it stands afterwards (with the sync queue in tests and
// development, the conversion has already run).
func startConversion(r *web.Request, upload models.Upload) (models.Upload, error) {
	if _, err := queue.Dispatch(r, jobs.ConvertUpload{UploadID: upload.ID}); err != nil {
		slog.ErrorContext(r, "Couldn't queue an office upload's conversion.", "upload", upload.ID, "error", err)
		if _, err := model.Query[models.Upload]().
			WhereEq("id", upload.ID).
			WhereEq("status", models.UploadConverting).
			Update(r, db.Values{"status": models.UploadFailed, "failure": jobs.ConversionFailed}); err != nil {
			return upload, err
		}
	}

	return model.Find[models.Upload](r, upload.ID)
}

// Show reports an upload's status, so the order page can wait for a Word or
// PowerPoint file to finish converting. Only files not yet on an order are
// shown, and only on their own shop's address.
func Show(r *web.Request) *web.Response {
	upload, err := unclaimed(r)
	if err != nil {
		return web.Fail(err)
	}

	if upload.Status == models.UploadConverting && date.Now(r).Sub(upload.CreatedAt) > StaleConversion {
		slog.WarnContext(r, "An office upload waited too long to be converted; is the queue worker running?", "upload", upload.ID)
		if _, err := model.Query[models.Upload]().
			WhereEq("id", upload.ID).
			WhereEq("status", models.UploadConverting).
			Update(r, db.Values{"status": models.UploadFailed, "failure": jobs.ConversionTimedOut}); err != nil {
			return web.Fail(err)
		}
		if upload, err = model.Find[models.Upload](r, upload.ID); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(localized(r, upload)).WithHeader("Cache-Control", "no-store")
}

// Preview sends the PDF a Word or PowerPoint upload was converted to, so the
// order page can show its first page before the order is sent.
func Preview(r *web.Request) *web.Response {
	upload, err := unclaimed(r)
	if err != nil {
		return web.Fail(err)
	}
	if !upload.IsConverted() || upload.Status != models.UploadReady {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(files.Disk(r), *upload.PDFPath).
		WithHeader("Content-Type", "application/pdf").
		WithHeader("Cache-Control", "private, no-store")
}

func unclaimed(r *web.Request) (models.Upload, error) {
	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return models.Upload{}, err
	}

	return model.Query[models.Upload]().
		WhereEq("shop_id", shop.ID).
		WhereNull("order_id").
		FromRoute(r, "upload")
}
