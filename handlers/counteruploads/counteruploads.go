// Package counteruploads lets staff attach files to a counter order. It works
// while online orders are switched off, because the file comes from the
// counter (a pen drive or a chat), not from the QR page.
package counteruploads

import (
	"go.laravel.com/web"

	"app/handlers/uploads"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	if !shop.IsActive() {
		return web.Invalid("file", "This shop isn't active yet, so files can't be attached.")
	}

	return uploads.Keep(r, shop, uploads.FromStaff)
}
