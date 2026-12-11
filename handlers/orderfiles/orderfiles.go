package orderfiles

import (
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/handlers/shoporders"
	"app/models"
)

// Show sends one of an order's files to the staff member who's printing it.
func Show(r *web.Request) *web.Response {
	order, err := shoporders.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	item, err := model.Query[models.OrderItem]().With("upload").WhereEq("order_id", order.ID).FromRoute(r, "item")
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskDownload(storage.Use("local"), item.Upload.Path, item.Upload.OriginalName)
}
