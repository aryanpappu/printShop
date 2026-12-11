package settings

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/orders"
	"app/handlers/paymentsettings"
	"app/models"
	"app/support/pricing"
)

type UpdateSettings struct {
	Name            string                `json:"name"`
	Address         string                `json:"address"`
	Phone           string                `json:"phone"`
	AcceptingOrders bool                  `json:"accepting_orders"`
	CollageSheetFee int64                 `json:"collage_sheet_fee"`
	Pages           []orders.PagePrice    `json:"pages"`
	Bindings        []orders.BindingPrice `json:"bindings"`
}

func (f *UpdateSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.CollageSheetFee, rule.Between[int64](0, 1_000_000)),
		rule.Field(&f.Pages, rule.Required, rule.Max(12)),
		rule.Field(&f.Bindings, rule.Max(3)),
	)
}

func Edit(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	rates, err := shop.Rates(r)
	if err != nil {
		return web.Fail(err)
	}

	orderURL, err := orders.PublicURL(r, shop)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Staff/Settings", inertia.Props{
		"shop":      shop,
		"prices":    orders.PriceList(rates),
		"order_url": orderURL,
		// Payments and receipts (handlers/paymentsettings).
		"payment_settings": paymentsettings.Props(shop.ID),
	})
}

func Update(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	before, err := shop.Rates(r)
	if err != nil {
		return web.Fail(err)
	}
	original := shop // for the activity log; saving updates shop in place

	rates := pricing.Rates{
		PerPage:         map[pricing.RateKey]int64{},
		Binding:         map[pricing.Binding]int64{},
		CollageSheetFee: form.CollageSheetFee,
	}
	for _, page := range form.Pages {
		if !validPage(page) {
			return web.Invalid("pages", "Each page price needs a known paper size, colour mode and sides, and can't be negative.")
		}
		rates.PerPage[pricing.RateKey{Size: page.PaperSize, Color: page.ColorMode, Sides: page.Sides}] = page.PricePerPage
	}
	for _, binding := range form.Bindings {
		if binding.Price < 0 || binding.Price > 1_000_000 || binding.Binding == pricing.NoBinding || !contains(pricing.Bindings, binding.Binding) {
			return web.Invalid("bindings", "Binding prices need a known binding, can't be negative and can't be more than Rs 10,000.")
		}
		rates.Binding[binding.Binding] = binding.Price
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, &shop, db.Values{
			"name":              form.Name,
			"address":           form.Address,
			"phone":             form.Phone,
			"accepting_orders":  form.AcceptingOrders,
			"collage_sheet_fee": form.CollageSheetFee,
		})
		if err != nil {
			return err
		}

		return actions.SavePrices(ctx, shop, rates)
	})
	if err != nil {
		return web.Fail(err)
	}

	recordSettings(r, original, form, before, rates)
	inertia.Flash(r, "toast", "Settings saved.")

	return web.Back()
}

func ownShop(r *web.Request) (models.Shop, error) {
	return models.StaffShop(r, models.ManageShopSettings)
}

func validPage(page orders.PagePrice) bool {
	return page.PricePerPage >= 0 && page.PricePerPage <= 1_000_000 &&
		contains(pricing.PaperSizes, page.PaperSize) &&
		contains(pricing.ColorModes, page.ColorMode) &&
		contains(pricing.AllSides, page.Sides)
}

func contains[T comparable](list []T, value T) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}

	return false
}
