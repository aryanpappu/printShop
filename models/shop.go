package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/support/pricing"
)

type Shop struct {
	ID              int64  `json:"id"`
	Slug            string `json:"slug"`
	Name            string `json:"name"`
	Address         string `json:"address" db:",default"`
	Phone           string `json:"phone" db:",default"`
	AcceptingOrders *bool  `json:"accepting_orders" db:",default"`
	CollageSheetFee int64  `json:"collage_sheet_fee" db:",default"`
	// StudentDiscountPercent is the student rate, a percentage off printed
	// pages (0 = none). See pricing.Discounts.
	StudentDiscountPercent int64 `json:"student_discount_percent" db:",default"`
	// Status is pending for a shop that signed up and waits for a platform
	// admin, active, or suspended. Only an active shop takes online orders.
	Status ShopStatus `json:"status" db:",default"`
	// MapURL is an optional Google Maps link to the shop, shown on the
	// order status page (see handlers/shophours).
	MapURL *string `json:"map_url"`
	// PPSetPaisa is the price of a set of eight passport-size photos; a
	// sheet of 16 is two sets. nil means the shop doesn't offer PP sheets.
	PPSetPaisa *int64    `json:"pp_set_paisa" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	PriceRules    []PriceRule    `json:"price_rules,omitzero" model:"has_many"`
	BindingPrices []BindingPrice `json:"binding_prices,omitzero" model:"has_many"`
}

func (Shop) RouteKeyName() string { return "slug" }

// IsAcceptingOrders reports whether customers can order online: the shop
// is active (not waiting for approval or suspended) and its owner has
// online orders switched on.
func (s Shop) IsAcceptingOrders() bool {
	return s.IsActive() && (s.AcceptingOrders == nil || *s.AcceptingOrders)
}

type PriceRule struct {
	ID           int64             `json:"id"`
	ShopID       int64             `json:"shop_id"`
	PaperSize    pricing.PaperSize `json:"paper_size"`
	ColorMode    pricing.ColorMode `json:"color_mode"`
	Sides        pricing.Sides     `json:"sides"`
	PricePerPage int64             `json:"price_per_page"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

type BindingPrice struct {
	ID        int64           `json:"id"`
	ShopID    int64           `json:"shop_id"`
	Binding   pricing.Binding `json:"binding"`
	Price     int64           `json:"price"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Rates loads the shop's price list.
func (s Shop) Rates(ctx context.Context) (pricing.Rates, error) {
	rules, err := model.Query[PriceRule]().WhereEq("shop_id", s.ID).Get(ctx)
	if err != nil {
		return pricing.Rates{}, err
	}

	bindings, err := model.Query[BindingPrice]().WhereEq("shop_id", s.ID).Get(ctx)
	if err != nil {
		return pricing.Rates{}, err
	}

	rates := pricing.Rates{
		PerPage:         make(map[pricing.RateKey]int64, len(rules)),
		Binding:         make(map[pricing.Binding]int64, len(bindings)),
		CollageSheetFee: s.CollageSheetFee,
	}
	if rates.Discounts, err = s.Discounts(ctx); err != nil {
		return pricing.Rates{}, err
	}
	for _, rule := range rules {
		rates.PerPage[pricing.RateKey{Size: rule.PaperSize, Color: rule.ColorMode, Sides: rule.Sides}] = rule.PricePerPage
	}
	for _, binding := range bindings {
		rates.Binding[binding.Binding] = binding.Price
	}

	return rates, nil
}

func ManageShopSettings(shop *Shop) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.WorksAt(shop.ID) && user.Role == Owner)
	}
}
