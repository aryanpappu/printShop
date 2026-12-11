package orderfiles

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/shoporders"
	"app/models"
	"app/support/files"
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

	// The retention job deletes the files of old collected or cancelled orders
	// and keeps the order itself, so say why the file isn't there any more.
	if item.Upload.PurgedAt != nil {
		return web.Abortf(http.StatusGone, "This file was deleted after the order was finished, as Chhapo keeps customers' files only for a few days. Ask the customer to send it again.")
	}

	// A Word or PowerPoint file downloads as the PDF it was converted to,
	// which is what prints; ?original=1 gives the file the customer sent.
	if item.Upload.IsConverted() && r.URL.Query().Get("original") != "1" {
		return web.DiskDownload(files.Disk(r), item.Upload.PrintPath(), item.Upload.PrintDownloadName())
	}

	return web.DiskDownload(files.Disk(r), item.Upload.Path, item.Upload.DownloadName())
}
