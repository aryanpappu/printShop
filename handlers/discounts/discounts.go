// Package discounts lets a shop's owner set bulk discounts and a student
// rate (see pricing.Discounts for how they work).
package discounts

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/audit"
	"app/support/pricing"
)

type UpdateDiscounts struct {
	StudentPercent int64  `json:"student_percent"`
	Tiers          []Tier `json:"tiers"`
}

func (f *UpdateDiscounts) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StudentPercent, rule.Between[int64](0, pricing.MaxDiscountPercent)).Label("student discount"),
		rule.Field(&f.Tiers, rule.Max(pricing.MaxDiscountTiers)).Label("bulk discounts"),
	)
}

type Tier struct {
	MinPages int64 `json:"min_pages"`
	Percent  int64 `json:"percent"`
}

func (t *Tier) Rules() validation.Rules {
	return validation.For(t,
		rule.Field(&t.MinPages, rule.Required, rule.Between[int64](pricing.MinTierPages, pricing.MaxTierPages)).Label("pages"),
		rule.Field(&t.Percent, rule.Required, rule.Between[int64](1, pricing.MaxDiscountPercent)).Label("discount"),
	)
}

// Update saves the shop's discounts. They apply to orders placed from now
// on; orders already placed keep the discount they got.
func Update(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageShopSettings)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateDiscounts]()
	if err != nil {
		return web.Fail(err)
	}

	discounts := pricing.Discounts{StudentPercent: form.StudentPercent, Tiers: make([]pricing.DiscountTier, 0, len(form.Tiers))}
	for _, tier := range form.Tiers {
		discounts.Tiers = append(discounts.Tiers, pricing.DiscountTier{MinPages: tier.MinPages, Percent: tier.Percent})
	}

	err = actions.SaveDiscounts(r, shop, discounts)
	if errors.Is(err, pricing.ErrBadDiscounts) {
		return web.Invalid("tiers", "Each bulk discount needs its own number of pages (2 or more) and a discount from 1% to 90%.")
	}
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action:      audit.DiscountsUpdated,
		SubjectType: "shop",
		SubjectID:   audit.ID(shop.ID),
		Details:     map[string]any{"student_percent": discounts.StudentPercent, "tiers": discounts.Sorted()},
	})

	inertia.Flash(r, "toast", "Discounts saved.")

	return web.Back()
}
