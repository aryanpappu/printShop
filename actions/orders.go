package actions

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/i18n"
	"app/support/pageranges"
	"app/support/pages"
	"app/support/pricing"
)

// ErrUploadsUnavailable means a file is missing, belongs to another shop, is
// already on an order, or is the wrong kind for where it was used.
var ErrUploadsUnavailable = errors.New("one or more files are no longer available, please upload them again")

type OrderRequest struct {
	CustomerName     string
	CustomerPhone    string
	PaperSize        pricing.PaperSize
	Mode             models.OrderMode
	Note             *string
	Items            []ItemRequest
	CollageUploadIDs []uuid.UUID
	// Student asks for the shop's student rate; staff check the ID at the
	// counter.
	Student bool
	// PPPhoto asks for a passport-size photo sheet (see pp_photos.go).
	PPPhoto *PPPhotoRequest
}

type ItemRequest struct {
	UploadID uuid.UUID
	Copies   int64
	Color    pricing.ColorMode
	Sides    pricing.Sides
	Binding  pricing.Binding
	// PageRange is the pages to print, such as "1-5, 8"; empty or "all"
	// prints every page. It is checked against the file's page count.
	PageRange string
}

// PlaceOrder prices the files a customer uploaded and puts the order in the
// shop's queue. Prices always come from the shop's current rates, never from
// the browser.
func PlaceOrder(ctx context.Context, shop models.Shop, req OrderRequest) (models.Order, error) {
	items := uniformItems(req)

	var order models.Order
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Read the prices under a shared lock on the shop, which SavePrices
		// locks for update, so an order is never priced from half of an old
		// price list and half of a new one.
		current, err := model.Query[models.Shop]().WhereEq("id", shop.ID).SharedLock().First(ctx)
		if err != nil {
			return fmt.Errorf("place order: lock shop: %w", err)
		}
		rates, err := current.Rates(ctx)
		if err != nil {
			return fmt.Errorf("place order: load rates: %w", err)
		}

		uploads, err := claimableUploads(ctx, shop.ID, items, withPPPhoto(req.CollageUploadIDs, req.PPPhoto))
		if err != nil {
			return err
		}
		if err := checkPPPhoto(req.PPPhoto, uploads); err != nil {
			return err
		}

		code, err := newOrderCode(ctx, shop.ID)
		if err != nil {
			return err
		}

		lines, total, err := priceItems(rates, req.PaperSize, items, uploads)
		if err != nil {
			return err
		}

		sheets, collageCost, err := rates.CollageCost(req.PaperSize, len(req.CollageUploadIDs))
		if err != nil {
			return err
		}
		lines = append(lines, collageLines(req.CollageUploadIDs, uploads)...)

		orderTotal, err := pricing.Add(total, collageCost)
		if err != nil {
			return err
		}
		if req.PPPhoto != nil {
			line, err := ppPhotoLine(current, *req.PPPhoto)
			if err != nil {
				return err
			}
			lines = append(lines, line)
			if orderTotal, err = pricing.Add(orderTotal, line.SubtotalPaisa); err != nil {
				return err
			}
		}
		discount, err := orderDiscount(rates, req.PaperSize, lines, req.Student)
		if err != nil {
			return err
		}

		order = models.Order{
			ShopID:        shop.ID,
			Code:          code,
			CustomerName:  strings.TrimSpace(req.CustomerName),
			CustomerPhone: strings.TrimSpace(req.CustomerPhone),
			PaperSize:     req.PaperSize,
			Mode:          req.Mode,
			Note:          req.Note,
			CollageSheets: sheets,
			CollagePaisa:  collageCost,
			TotalPaisa:    orderTotal,

			Locale: string(i18n.MessageLocale(ctx)),
		}
		applyDiscount(&order, req.Student, discount)
		if err := model.Create(ctx, &order); err != nil {
			return fmt.Errorf("place order: create: %w", err)
		}

		for i := range lines {
			lines[i].OrderID = order.ID
		}
		if err := model.CreateMany(ctx, lines); err != nil {
			return fmt.Errorf("place order: items: %w", err)
		}

		_, err = model.Query[models.Upload]().
			WhereIn("id", model.Keys(mapValues(uploads))).
			Update(ctx, db.Values{"order_id": order.ID})

		return err
	})
	if err != nil {
		return models.Order{}, err
	}

	return order, nil
}

// uniformItems applies the first file's settings to every file when the
// customer chose one setting for the whole order...
func uniformItems(req OrderRequest) []ItemRequest {
	if req.Mode != models.Uniform || len(req.Items) == 0 {
		return req.Items
	}

	first := req.Items[0]
	items := make([]ItemRequest, len(req.Items))
	for i, item := range req.Items {
		items[i] = ItemRequest{
			UploadID: item.UploadID,
			Copies:   first.Copies,
			Color:    first.Color,
			Sides:    first.Sides,
			Binding:  first.Binding,
			// Each file keeps its own pages: they depend on the file.
			PageRange: item.PageRange,
		}
	}

	return items
}

func claimableUploads(ctx context.Context, shopID int64, items []ItemRequest, collage []uuid.UUID) (map[uuid.UUID]models.Upload, error) {
	ids := make([]uuid.UUID, 0, len(items)+len(collage))
	for _, item := range items {
		ids = append(ids, item.UploadID)
	}
	ids = append(ids, collage...)

	found, err := model.Query[models.Upload]().
		WhereEq("shop_id", shopID).
		WhereNull("order_id").
		WhereIn("id", ids).
		LockForUpdate().
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("place order: load uploads: %w", err)
	}

	uploads := make(map[uuid.UUID]models.Upload, len(found))
	for _, upload := range found {
		uploads[upload.ID] = upload
	}
	if len(uploads) != len(ids) {
		return nil, ErrUploadsUnavailable
	}

	for _, id := range collage {
		if uploads[id].Kind != pages.Photo {
			return nil, ErrUploadsUnavailable
		}
	}
	// A Word or PowerPoint file prints only once it has been converted.
	for _, upload := range uploads {
		if upload.Status == models.UploadConverting {
			return nil, ErrUploadsNotReady
		}
		if !upload.IsReady() {
			return nil, ErrUploadsUnavailable
		}
	}

	return uploads, nil
}

func priceItems(rates pricing.Rates, size pricing.PaperSize, items []ItemRequest, uploads map[uuid.UUID]models.Upload) ([]models.OrderItem, int64, error) {
	lines := make([]models.OrderItem, 0, len(items))
	total := int64(0)

	for i, item := range items {
		upload := uploads[item.UploadID]
		binding := item.Binding
		if binding == "" {
			binding = pricing.NoBinding
		}

		selection, err := pageranges.Parse(item.PageRange, upload.PageCount)
		if err != nil {
			return nil, 0, &PageRangeError{Index: i, Err: err}
		}

		cost, err := rates.ItemCost(size, pricing.Item{
			Pages:   selection.Pages,
			Copies:  item.Copies,
			Color:   item.Color,
			Sides:   item.Sides,
			Binding: binding,
		})
		if err != nil {
			return nil, 0, err
		}

		total, err = pricing.Add(total, cost)
		if err != nil {
			return nil, 0, err
		}
		lines = append(lines, models.OrderItem{
			UploadID:      upload.ID,
			Kind:          models.DocumentItem,
			Copies:        item.Copies,
			ColorMode:     item.Color,
			Sides:         item.Sides,
			Binding:       binding,
			PageCount:     selection.Pages,
			PageRange:     pageRangeText(selection),
			SubtotalPaisa: cost,
		})
	}

	return lines, total, nil
}

func collageLines(ids []uuid.UUID, uploads map[uuid.UUID]models.Upload) []models.OrderItem {
	lines := make([]models.OrderItem, 0, len(ids))
	for _, id := range ids {
		lines = append(lines, models.OrderItem{
			UploadID:  id,
			Kind:      models.CollagePhoto,
			Copies:    1,
			ColorMode: pricing.FullColor,
			Sides:     pricing.SingleSided,
			Binding:   pricing.NoBinding,
			PageCount: uploads[id].PageCount,
		})
	}

	return lines
}

// Codes skip look-alike characters so they're easy to read out at the counter...
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

func newOrderCode(ctx context.Context, shopID int64) (string, error) {
	for range 10 {
		code := randomCode(5)

		taken, err := model.Query[models.Order]().WhereEq("shop_id", shopID).WhereEq("code", code).Exists(ctx)
		if err != nil {
			return "", fmt.Errorf("place order: check code: %w", err)
		}
		if !taken {
			return code, nil
		}
	}

	return "", errors.New("place order: could not find a free order code")
}

func randomCode(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)

	code := make([]byte, n)
	for i, b := range buf {
		code[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}

	return string(code)
}

func mapValues(uploads map[uuid.UUID]models.Upload) []models.Upload {
	values := make([]models.Upload, 0, len(uploads))
	for _, upload := range uploads {
		values = append(values, upload)
	}

	return values
}
