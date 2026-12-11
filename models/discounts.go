package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/support/pricing"
)

// DiscountTier is one of a shop's bulk discounts: Percent off printed pages
// once an order prints at least MinPages pages.
type DiscountTier struct {
	ID        int64     `json:"id"`
	ShopID    int64     `json:"shop_id"`
	MinPages  int64     `json:"min_pages"`
	Percent   int64     `json:"percent"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Discounts loads the shop's bulk tiers and student rate.
func (s Shop) Discounts(ctx context.Context) (pricing.Discounts, error) {
	tiers, err := model.Query[DiscountTier]().WhereEq("shop_id", s.ID).OrderBy("min_pages").Get(ctx)
	if err != nil {
		return pricing.Discounts{}, err
	}

	discounts := pricing.Discounts{Tiers: make([]pricing.DiscountTier, 0, len(tiers)), StudentPercent: s.StudentDiscountPercent}
	for _, tier := range tiers {
		discounts.Tiers = append(discounts.Tiers, pricing.DiscountTier{MinPages: tier.MinPages, Percent: tier.Percent})
	}

	return discounts, nil
}

// ShopStatus says whether a shop may take online orders.
type ShopStatus string

const (
	// ShopPending is a shop that signed up itself and waits for a platform
	// admin to approve it. Its owner can set it up; customers can't order.
	ShopPending   ShopStatus = "pending"
	ShopActive    ShopStatus = "active"
	ShopSuspended ShopStatus = "suspended"
)

// IsActive reports whether the platform lets the shop take orders. A shop
// loaded before the status column existed counts as active.
func (s Shop) IsActive() bool {
	return s.Status == "" || s.Status == ShopActive
}
