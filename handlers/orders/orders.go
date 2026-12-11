package orders

import (
	"errors"
	"uuid"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/pricing"
)

type StoreOrder struct {
	CustomerName     string            `json:"customer_name"`
	CustomerPhone    string            `json:"customer_phone"`
	PaperSize        pricing.PaperSize `json:"paper_size"`
	Mode             models.OrderMode  `json:"mode"`
	Note             *string           `json:"note"`
	Items            []StoreOrderItem  `json:"items"`
	CollageUploadIDs []uuid.UUID       `json:"collage_upload_ids"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerName, rule.Required, rule.Max(100)),
		rule.Field(&f.CustomerPhone, rule.Max(20), rule.Regex(`^[0-9+\- ]*$`)),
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
}

func (i *StoreOrderItem) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.UploadID, rule.Required),
		rule.Field(&i.Copies, rule.Required, rule.Between[int64](1, 500)),
		rule.Field(&i.ColorMode, rule.Required, rule.In(pricing.ColorModes...)),
		rule.Field(&i.Sides, rule.Required, rule.In(pricing.AllSides...)),
		rule.Field(&i.Binding, rule.Required, rule.In(pricing.Bindings...)),
	)
}

// Create shows a shop's self-service order page, the page its QR code opens.
func Create(r *web.Request) *web.Response {
	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return web.Fail(err)
	}

	rates, err := shop.Rates(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Create", inertia.Props{
		"shop":                     shop,
		"prices":                   PriceList(rates),
		"photos_per_collage_sheet": pricing.PhotosPerCollageSheet,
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
	if len(form.Items) == 0 && len(form.CollageUploadIDs) == 0 {
		return web.Invalid("items", "Add at least one file to print.")
	}

	order, err := actions.PlaceOrder(r, shop, toRequest(form))
	if errors.Is(err, actions.ErrUploadsUnavailable) {
		return web.Invalid("items", err.Error())
	}
	if errors.Is(err, pricing.ErrNoRate) {
		return web.Invalid("items", "This shop doesn't offer one of the paper, colour, sides or binding options you picked. Please choose another.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("orders.show", "order", order.ID)
}

// Show is the customer's receipt and status page. Its address carries the
// order's random ID, so only the person who placed the order has the link.
func Show(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().With("shop", "items.upload").FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Show", inertia.Props{"order": order})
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
	}
}
