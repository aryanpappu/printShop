package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/pricing"
)

// OpenShop creates a shop with a starting price list.
func OpenShop(ctx context.Context, shop *models.Shop) error {
	rates := pricing.Defaults()
	shop.CollageSheetFee = rates.CollageSheetFee

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, shop); err != nil {
			return fmt.Errorf("open shop: %w", err)
		}

		return SavePrices(ctx, *shop, rates)
	})
}

// SavePrices replaces a shop's price list.
func SavePrices(ctx context.Context, shop models.Shop, rates pricing.Rates) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.PriceRule]().WhereEq("shop_id", shop.ID).Delete(ctx); err != nil {
			return fmt.Errorf("save prices: %w", err)
		}
		if _, err := model.Query[models.BindingPrice]().WhereEq("shop_id", shop.ID).Delete(ctx); err != nil {
			return fmt.Errorf("save prices: %w", err)
		}

		rules := make([]models.PriceRule, 0, len(rates.PerPage))
		for key, price := range rates.PerPage {
			rules = append(rules, models.PriceRule{
				ShopID: shop.ID, PaperSize: key.Size, ColorMode: key.Color, Sides: key.Sides, PricePerPage: price,
			})
		}
		if err := model.CreateMany(ctx, rules); err != nil {
			return fmt.Errorf("save prices: %w", err)
		}

		bindings := make([]models.BindingPrice, 0, len(rates.Binding))
		for binding, price := range rates.Binding {
			bindings = append(bindings, models.BindingPrice{ShopID: shop.ID, Binding: binding, Price: price})
		}
		if len(bindings) == 0 {
			return nil
		}

		return model.CreateMany(ctx, bindings)
	})
}
