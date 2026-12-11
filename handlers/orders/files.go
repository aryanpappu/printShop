package orders

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/hours"
	"app/support/pageranges"
	"app/support/ppsheet"
	"app/support/pricing"
)

// StorePPPhoto is a passport-size photo sheet on the order form.
type StorePPPhoto struct {
	UploadID uuid.UUID `json:"upload_id"`
	PerSheet int64     `json:"per_sheet"`
	Sheets   int64     `json:"sheets"`
}

// PPPhotoOptions tells the order page which PP sheet layouts it may offer.
type PPPhotoOptions struct {
	PerSheet      []int64 `json:"per_sheet"`
	MaxSheets     int     `json:"max_sheets"`
	PhotosPerSet  int64   `json:"photos_per_set"`
	WidthMM       float64 `json:"width_mm"`
	HeightMM      float64 `json:"height_mm"`
	MaxPageRanges int     `json:"max_page_range_length"`
}

func ppPhotoOptions() PPPhotoOptions {
	return PPPhotoOptions{
		PerSheet:      ppsheet.PerSheetChoices,
		MaxSheets:     ppsheet.MaxSheets,
		PhotosPerSet:  pricing.PhotosPerPPSet,
		WidthMM:       ppsheet.PhotoWidthMM,
		HeightMM:      ppsheet.PhotoHeightMM,
		MaxPageRanges: pageranges.MaxLength,
	}
}

func checkPPPhoto(pp *StorePPPhoto) *web.Response {
	if pp == nil {
		return nil
	}
	if pp.UploadID == (uuid.UUID{}) {
		return web.Invalid("pp_photo", "Add the photo for your passport-size photos.")
	}
	if !slices.Contains(ppsheet.PerSheetChoices, pp.PerSheet) {
		return web.Invalid("pp_photo.per_sheet", "Choose 8 or 16 photos on a sheet.")
	}
	if pp.Sheets < 1 || pp.Sheets > ppsheet.MaxSheets {
		return web.Invalid("pp_photo.sheets", fmt.Sprintf("Choose from 1 to %d sheets.", ppsheet.MaxSheets))
	}

	return nil
}

func ppPhotoRequest(pp *StorePPPhoto) *actions.PPPhotoRequest {
	if pp == nil {
		return nil
	}

	return &actions.PPPhotoRequest{UploadID: pp.UploadID, PerSheet: pp.PerSheet, Sheets: pp.Sheets}
}

// filesProblem answers an order that can't be placed because of one of its
// files, or returns nil.
func filesProblem(err error) *web.Response {
	if rangeErr, ok := errors.AsType[*actions.PageRangeError](err); ok {
		return web.Invalid(fmt.Sprintf("items.%d.page_range", rangeErr.Index), rangeErr.Error())
	}
	if errors.Is(err, actions.ErrUploadsNotReady) {
		return web.Invalid("items", "One of your files is still being converted. Please wait until it shows its page count, then send again.")
	}
	if errors.Is(err, actions.ErrPPPhotosNotOffered) {
		return web.Invalid("pp_photo", "This shop doesn't print passport-size photo sheets. Please remove them or ask at the counter.")
	}

	return nil
}

// ShopHours is what the customer pages show about when the shop is open.
type ShopHours struct {
	Status   hours.Status    `json:"status"`
	Week     []hours.WeekDay `json:"week"`
	Closures []hours.Closure `json:"closures"`
	MapURL   *string         `json:"map_url"`
}

func shopHours(r *web.Request, shop models.Shop) ShopHours {
	result := ShopHours{Week: []hours.WeekDay{}, Closures: []hours.Closure{}, MapURL: shop.MapURL}

	schedule, err := models.ShopSchedule(r, shop.ID)
	if err != nil {
		// The hours are a nicety: the page works without them.
		slog.WarnContext(r, "Couldn't load a shop's opening hours.", "shop", shop.ID, "error", err)

		return result
	}
	if !schedule.Configured() {
		return result
	}

	now := date.Now(r)
	result.Status = schedule.At(now)
	result.Week = schedule.Week()
	result.Closures = schedule.Upcoming(now, 3)

	return result
}
