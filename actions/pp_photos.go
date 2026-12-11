package actions

import (
	"errors"
	"fmt"
	"slices"
	"uuid"

	"app/models"
	"app/support/pageranges"
	"app/support/pages"
	"app/support/ppsheet"
	"app/support/pricing"
)

// ErrUploadsNotReady means a Word or PowerPoint file is still being
// converted to PDF.
var ErrUploadsNotReady = errors.New("one of your files is still being converted, please wait until it shows its page count")

// ErrPPPhotosNotOffered means the shop has no price for passport-size photo
// sheets.
var ErrPPPhotosNotOffered = errors.New("this shop doesn't print passport-size photo sheets")

// PageRangeError says which file's page range can't be used, by its place
// in the order's items.
type PageRangeError struct {
	Index int
	Err   error
}

func (e *PageRangeError) Error() string { return e.Err.Error() }
func (e *PageRangeError) Unwrap() error { return e.Err }

// PPPhotoRequest is a passport-size photo sheet: one photo, PerSheet (8 or
// 16) copies on each of Sheets A4 sheets.
type PPPhotoRequest struct {
	UploadID uuid.UUID
	PerSheet int64
	Sheets   int64
}

func withPPPhoto(collage []uuid.UUID, pp *PPPhotoRequest) []uuid.UUID {
	if pp == nil {
		return collage
	}

	return append(slices.Clone(collage), pp.UploadID)
}

func checkPPPhoto(pp *PPPhotoRequest, uploads map[uuid.UUID]models.Upload) error {
	if pp == nil {
		return nil
	}
	if uploads[pp.UploadID].Kind != pages.Photo {
		return ErrUploadsUnavailable
	}
	if !slices.Contains(ppsheet.PerSheetChoices, pp.PerSheet) || pp.Sheets < 1 || pp.Sheets > ppsheet.MaxSheets {
		return fmt.Errorf("place order: %d photos on %d sheets isn't a PP photo sheet", pp.PerSheet, pp.Sheets)
	}

	return nil
}

// ppPhotoLine prices a passport-size photo sheet at the shop's current set
// price.
func ppPhotoLine(shop models.Shop, pp PPPhotoRequest) (models.OrderItem, error) {
	if shop.PPSetPaisa == nil {
		return models.OrderItem{}, ErrPPPhotosNotOffered
	}

	cost, err := pricing.PPPhotoCost(*shop.PPSetPaisa, pp.PerSheet, pp.Sheets)
	if err != nil {
		return models.OrderItem{}, err
	}

	return models.OrderItem{
		UploadID:       pp.UploadID,
		Kind:           models.PPPhoto,
		Copies:         pp.Sheets,
		ColorMode:      pricing.FullColor,
		Sides:          pricing.SingleSided,
		Binding:        pricing.NoBinding,
		PageCount:      1,
		PhotosPerSheet: &pp.PerSheet,
		SubtotalPaisa:  cost,
	}, nil
}

func pageRangeText(selection pageranges.Selection) *string {
	if selection.All() {
		return nil
	}

	return &selection.Text
}
