package orders

import (
	"errors"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/payments"
	"app/handlers/uploads"
	"app/models"
	"app/support/pageranges"
	"app/support/pricing"
)

// MobilePattern accepts a Nepali mobile number (98XXXXXXXX or 97XXXXXXXX),
// with an optional +977 prefix and spaces or dashes between digits. It is the
// only kind of number the ready SMS can reach. The order page checks the same
// pattern before sending.
const MobilePattern = `^(\+?977[ -]?)?9[78]([ -]?[0-9]){8}$`

type StoreOrder struct {
	CustomerName     string            `json:"customer_name"`
	CustomerPhone    string            `json:"customer_phone"`
	PaperSize        pricing.PaperSize `json:"paper_size"`
	Mode             models.OrderMode  `json:"mode"`
	Note             *string           `json:"note"`
	Items            []StoreOrderItem  `json:"items"`
	CollageUploadIDs []uuid.UUID       `json:"collage_upload_ids"`
	// Student asks for the shop's student rate (shown at the counter with an ID).
	Student bool `json:"student"`
	// PPPhoto is an optional passport-size photo sheet (see pp_photos.go).
	PPPhoto *StorePPPhoto `json:"pp_photo"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerName, rule.Required, rule.Max(100)).Label("name"),
		rule.Field(&f.CustomerPhone, rule.Max(20), rule.Regex(MobilePattern).
			Message("Enter a 10-digit mobile number that starts with 98 or 97, or leave it empty.")).Label("mobile number"),
		rule.Field(&f.PaperSize, rule.Required, rule.In(pricing.PaperSizes...)),
		rule.Field(&f.Mode, rule.Required, rule.In(models.Uniform, models.PerFile)),
		rule.Field(&f.Note, rule.Max(500)),
		rule.Field(&f.Items, rule.Max(50)),
		rule.Field(&f.CollageUploadIDs, rule.Max(48), rule.Each(rule.Distinct)),
	)
}

type StoreOrderItem struct {
	UploadID  uuid.UUID         `json:"upload_id"`
	Copies    int64             `json:"copies"`
	ColorMode pricing.ColorMode `json:"color_mode"`
	Sides     pricing.Sides     `json:"sides"`
	Binding   pricing.Binding   `json:"binding"`
	// PageRange is the pages to print, such as "1-5, 8"; empty prints all.
	PageRange string `json:"page_range"`
}

func (i *StoreOrderItem) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.UploadID, rule.Required).Label("file"),
		rule.Field(&i.Copies, rule.Required, rule.Between[int64](1, 500)).Label("copies"),
		rule.Field(&i.ColorMode, rule.Required, rule.In(pricing.ColorModes...)).Label("colour"),
		rule.Field(&i.Sides, rule.Required, rule.In(pricing.AllSides...)).Label("sides"),
		rule.Field(&i.Binding, rule.Required, rule.In(pricing.Bindings...)).Label("binding"),
		rule.Field(&i.PageRange, rule.Max(pageranges.MaxLength)).Label("pages"),
	)
}

// Create shows a shop's self-service order page, the page its QR code opens.
func Create(r *web.Request) *web.Response {
	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return web.Fail(err)
	}
	// A shop waiting for approval, or suspended, shows as not taking orders
	// even if its owner switched online orders on.
	shop.AcceptingOrders = new(shop.IsAcceptingOrders())

	rates, err := shop.Rates(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Create", inertia.Props{
		"shop":                     shop,
		"prices":                   PriceList(rates),
		"photos_per_collage_sheet": pricing.PhotosPerCollageSheet,
		"max_upload_kb":            uploads.MaxKilobytes,
		"office_files":             uploads.OfficeAccepted(r),
		"pp_photos":                ppPhotoOptions(),
		"shop_hours":               shopHours(r, shop),
	})
}

func Store(r *web.Request) *web.Response {
	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return web.Fail(err)
	}
	if !shop.IsAcceptingOrders() {
		return web.Invalid("shop", "This shop isn't taking online orders right now. Please ask at the counter.")
	}

	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Items) == 0 && len(form.CollageUploadIDs) == 0 && form.PPPhoto == nil {
		return web.Invalid("items", "Add at least one file to print.")
	}
	if res := checkPPPhoto(form.PPPhoto); res != nil {
		return res
	}

	order, err := actions.PlaceOrder(r, shop, toRequest(form))
	if errors.Is(err, actions.ErrUploadsUnavailable) {
		return web.Invalid("items", err.Error())
	}
	if errors.Is(err, pricing.ErrNoRate) {
		return web.Invalid("items", "This shop doesn't offer one of the paper, colour, sides or binding options you picked. Please choose another.")
	}
	if res := filesProblem(err); res != nil {
		return res
	}
	if errors.Is(err, pricing.ErrTooLarge) {
		return web.Invalid("items", "This order is too large to price. Please lower the number of copies.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("orders.show", "order", order.ID)
}

// Show is the customer's receipt and status page. Its address carries the
// order's random ID, so only the person who placed the order has the link.
func Show(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().With("shop", "items.upload", "service_lines").FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	ahead, err := ordersAhead(r, order)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Show", inertia.Props{"order": order, "queue_ahead": ahead, "shop_hours": shopHours(r, *order.Shop),
		// How the customer may pay (handlers/payments).
		"payment": payments.ForCustomer(order),
	})
}

// ordersAhead counts the shop's orders placed before this one that are still
// waiting or printing. It is nil once this order is ready or finished, because
// the queue no longer matters to the customer then.
func ordersAhead(r *web.Request, order models.Order) (*int, error) {
	if order.Status != models.Pending && order.Status != models.Printing {
		return nil, nil
	}

	count, err := db.Table("orders").
		WhereEq("shop_id", order.ShopID).
		WhereIn("status", []models.OrderStatus{models.Pending, models.Printing}).
		WhereLt("created_at", order.CreatedAt).
		Count(r)
	if err != nil {
		return nil, err
	}

	return &count, nil
}

func toRequest(form StoreOrder) actions.OrderRequest {
	items := make([]actions.ItemRequest, len(form.Items))
	for i, item := range form.Items {
		items[i] = actions.ItemRequest{
			UploadID: item.UploadID,
			Copies:   item.Copies,
			Color:    item.ColorMode,
			Sides:    item.Sides,
			Binding:  item.Binding,
			// Kept per file in both modes: the pages depend on the file.
			PageRange: item.PageRange,
		}
	}

	return actions.OrderRequest{
		CustomerName:     form.CustomerName,
		CustomerPhone:    form.CustomerPhone,
		PaperSize:        form.PaperSize,
		Mode:             form.Mode,
		Note:             form.Note,
		Items:            items,
		CollageUploadIDs: form.CollageUploadIDs,
		Student:          form.Student,
		PPPhoto:          ppPhotoRequest(form.PPPhoto),
	}
}
