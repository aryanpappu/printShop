package uploads

import (
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/pages"
)

// MaxKilobytes is the largest file a customer may upload...
const MaxKilobytes = 25 * 1024

type StoreUpload struct {
	File *web.Upload `json:"file"`
}

func (f *StoreUpload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Mimes("pdf", "jpg", "png", "webp"), rule.Max(MaxKilobytes)),
	)
}

// Store keeps one file a customer picked and reports how many pages it prints,
// so the order page can show a price before the order is placed.
func Store(r *web.Request) *web.Response {
	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return web.Fail(err)
	}
	if !shop.IsAcceptingOrders() {
		return web.Invalid("file", "This shop isn't taking online orders right now.")
	}

	form, err := r.Validate[StoreUpload]()
	if err != nil {
		return web.Fail(err)
	}

	count, kind, err := pages.Count(r, form.File.Path(), form.File.ContentType())
	if err != nil {
		return web.Invalid("file", "We couldn't read this file. Please upload a PDF, JPG, PNG or WebP that isn't password protected.")
	}

	path, err := form.File.Store(r, storage.Use("local"), fmt.Sprintf("uploads/%d", shop.ID))
	if err != nil {
		return web.Fail(err)
	}

	upload := models.Upload{
		ShopID:       shop.ID,
		OriginalName: form.File.Name,
		Path:         path,
		ContentType:  form.File.ContentType(),
		SizeBytes:    form.File.Size,
		PageCount:    count,
		Kind:         kind,
	}
	if err := model.Create(r, &upload); err != nil {
		return web.Fail(err)
	}

	return web.Created(upload)
}
