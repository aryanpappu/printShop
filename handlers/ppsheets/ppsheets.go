// Package ppsheets gives staff the print-ready PDF of an order's
// passport-size photo sheets.
package ppsheets

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/shoporders"
	"app/models"
	"app/support/files"
	"app/support/ppsheet"
)

// ErrPurged means the photo was deleted after the order was finished.
var ErrPurged = errors.New("ppsheets: the photo was deleted")

// Show sends the PP sheet PDF of the order's item.
func Show(r *web.Request) *web.Response {
	order, err := shoporders.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	item, err := model.Query[models.OrderItem]().With("upload").
		WhereEq("order_id", order.ID).WhereEq("kind", models.PPPhoto).FromRoute(r, "item")
	if err != nil {
		return web.Fail(err)
	}

	pdf, err := Render(r, order, item)
	if errors.Is(err, ErrPurged) {
		return web.Abortf(http.StatusGone, "This photo was deleted after the order was finished, as Chhapo keeps customers' files only for a few days. Ask the customer to send it again.")
	}
	if errors.Is(err, ppsheet.ErrTooLarge) {
		return web.Abortf(http.StatusUnprocessableEntity, "This photo is too large to lay out on a sheet. Download the photo itself and print it another way.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamDownload(FileName(order, item), func(w io.Writer) error {
		_, err := w.Write(pdf)

		return err
	})
}

// FileName is the PDF's download name, such as "A1B2-pp-photos-16x2.pdf".
func FileName(order models.Order, item models.OrderItem) string {
	return fmt.Sprintf("%s-pp-photos-%dx%d.pdf", order.Code, perSheet(item), item.Copies)
}

// Render lays the item's photo out on its sheets. item must have its upload
// loaded.
func Render(ctx context.Context, order models.Order, item models.OrderItem) ([]byte, error) {
	if item.Kind != models.PPPhoto || item.Upload == nil {
		return nil, fmt.Errorf("ppsheets: item %d isn't a PP photo sheet", item.ID)
	}
	if item.Upload.PurgedAt != nil {
		return nil, ErrPurged
	}

	photo, err := files.Disk(ctx).ReadStream(ctx, item.Upload.Path)
	if err != nil {
		return nil, fmt.Errorf("ppsheets: open photo: %w", err)
	}
	defer photo.Close()

	var pdf bytes.Buffer
	err = ppsheet.Write(&pdf, photo, ppsheet.Sheet{
		PerSheet: int(perSheet(item)),
		Sheets:   int(item.Copies),
		Label:    fmt.Sprintf("Order %s - %d PP photos per sheet, %d sheet(s) - cut on the marks", order.Code, perSheet(item), item.Copies),
	})
	if err != nil {
		return nil, err
	}

	return pdf.Bytes(), nil
}

func perSheet(item models.OrderItem) int64 {
	if item.PhotosPerSheet == nil {
		return 8
	}

	return *item.PhotosPerSheet
}
