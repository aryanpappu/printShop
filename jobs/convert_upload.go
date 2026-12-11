package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"
	"uuid"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/models"
	"app/services"
	"app/support/files"
	"app/support/office"
	"app/support/pages"
)

// Messages the order page shows on a file whose conversion failed.
const (
	ConversionUnavailable = "This shop can't open Word or PowerPoint files right now. Please save the file as a PDF and upload that."
	ConversionTimedOut    = "This file took too long to convert. Please save it as a PDF and upload that."
	ConversionFailed      = "We couldn't open this file. Check that it opens on your phone or computer and isn't password protected, or save it as a PDF and upload that."
	ConversionUnreadable  = "The converted file couldn't be read. Please save it as a PDF and upload that."
)

// ConvertUpload turns a Word, PowerPoint or OpenDocument upload into a PDF
// with LibreOffice and counts its pages, so it prices and prints like any
// PDF. Only one conversion runs at a time across the queue workers; a job
// that finds another one running waits its turn on the queue.
type ConvertUpload struct {
	UploadID uuid.UUID
}

func (ConvertUpload) JobName() string { return "uploads.convert" }

func (ConvertUpload) JobOptions() queue.Options {
	return queue.Options{
		// Waiting for another conversion releases the job, which doesn't
		// count as an error; a real error is retried once.
		RetryFor:  30 * time.Minute,
		MaxErrors: 2,
		// The converter enforces OFFICE_TIMEOUT_SECONDS (at most 15
		// minutes) itself; this only stops a stuck attempt.
		Timeout: 17 * time.Minute,
	}
}

func (j ConvertUpload) Handle(ctx context.Context) error {
	upload, err := model.Find[models.Upload](ctx, j.UploadID)
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	if err != nil {
		return err
	}
	if upload.Status != models.UploadConverting {
		return nil
	}

	settings := services.From(ctx).Office
	if !settings.Enabled {
		return markFailed(ctx, upload.ID, ConversionUnavailable)
	}

	lock := cache.Lock("uploads:convert", settings.Timeout+2*time.Minute)
	acquired, err := lock.Run(ctx, func(ctx context.Context) error {
		return convert(ctx, upload, office.Converter{Binary: settings.Binary, Timeout: settings.Timeout})
	})
	if err != nil {
		return err
	}
	if !acquired {
		return queue.Release(10 * time.Second)
	}

	return nil
}

// Failed marks the upload failed once the job gives up, so the order page
// stops waiting for it.
func (j ConvertUpload) Failed(ctx context.Context, err error) error {
	slog.ErrorContext(ctx, "Converting an office upload failed.", "upload", j.UploadID, "error", err)

	return markFailed(ctx, j.UploadID, ConversionFailed)
}

func convert(ctx context.Context, upload models.Upload, converter office.Converter) error {
	ext, ok := pages.OfficeTypes[upload.ContentType]
	if !ok {
		return markFailed(ctx, upload.ID, ConversionFailed)
	}

	disk := files.Disk(ctx)
	source, err := disk.ReadStream(ctx, upload.Path)
	if err != nil {
		return fmt.Errorf("convert upload: read: %w", err)
	}
	result, err := converter.Convert(ctx, source, ext)
	_ = source.Close()
	switch {
	case errors.Is(err, office.ErrUnavailable):
		slog.ErrorContext(ctx, "LibreOffice isn't installed, so office uploads can't be converted. Install it or set OFFICE_CONVERSION=false.", "error", err)
		return markFailed(ctx, upload.ID, ConversionUnavailable)
	case errors.Is(err, office.ErrTimeout):
		slog.WarnContext(ctx, "An office upload took too long to convert.", "upload", upload.ID, "shop", upload.ShopID)
		return markFailed(ctx, upload.ID, ConversionTimedOut)
	case errors.Is(err, office.ErrFailed):
		slog.WarnContext(ctx, "An office upload couldn't be converted.", "upload", upload.ID, "shop", upload.ShopID, "error", err)
		return markFailed(ctx, upload.ID, ConversionFailed)
	case err != nil:
		return fmt.Errorf("convert upload: %w", err)
	}
	defer result.Close()

	count, _, err := pages.Count(ctx, result.Path, "application/pdf")
	if errors.Is(err, pages.ErrBusy) {
		return err
	}
	if err != nil {
		slog.WarnContext(ctx, "A converted office upload couldn't be read.", "upload", upload.ID, "error", err)
		return markFailed(ctx, upload.ID, ConversionUnreadable)
	}

	pdfPath := fmt.Sprintf("uploads/%d/%s.pdf", upload.ShopID, upload.ID)
	pdf, err := os.Open(result.Path)
	if err != nil {
		return fmt.Errorf("convert upload: open pdf: %w", err)
	}
	err = disk.WriteStream(ctx, pdfPath, pdf)
	_ = pdf.Close()
	if err != nil {
		return fmt.Errorf("convert upload: store pdf: %w", err)
	}

	updated, err := model.Query[models.Upload]().
		WhereEq("id", upload.ID).
		WhereEq("status", models.UploadConverting).
		Update(ctx, db.Values{"status": models.UploadReady, "pdf_path": pdfPath, "page_count": count, "failure": nil})
	if err != nil || updated == 0 {
		// The upload was removed (or failed) meanwhile: don't leave its PDF
		// behind with nothing pointing at it.
		if deleteErr := disk.Delete(ctx, pdfPath); deleteErr != nil {
			slog.WarnContext(ctx, "Couldn't delete the PDF of a removed upload.", "upload", upload.ID, "error", deleteErr)
		}
	}

	return err
}

func markFailed(ctx context.Context, id uuid.UUID, reason string) error {
	_, err := model.Query[models.Upload]().
		WhereEq("id", id).
		WhereEq("status", models.UploadConverting).
		Update(ctx, db.Values{"status": models.UploadFailed, "failure": reason})

	return err
}
