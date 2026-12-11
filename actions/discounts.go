package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/pricing"
)

// orderDiscount works out an order's discount from its document lines: the
// pages they print and what those pages cost before binding (see
// pricing.Discounts). Photo sheets and services are never discounted.
func orderDiscount(rates pricing.Rates, size pricing.PaperSize, lines []models.OrderItem, student bool) (pricing.Discount, error) {
	pages, printing := int64(0), int64(0)
	for _, line := range lines {
		if line.Kind != models.DocumentItem {
			continue
		}

		item := pricing.Item{Pages: line.PageCount, Copies: line.Copies, Color: line.ColorMode, Sides: line.Sides}
		cost, err := rates.PrintCost(size, item)
		if err != nil {
			return pricing.Discount{}, err
		}
		printed, err := pricing.Mul(line.PageCount, line.Copies)
		if err != nil {
			return pricing.Discount{}, err
		}
		if pages, err = pricing.Add(pages, printed); err != nil {
			return pricing.Discount{}, err
		}
		if printing, err = pricing.Add(printing, cost); err != nil {
			return pricing.Discount{}, err
		}
	}

	return rates.Discounts.Apply(pages, printing, student)
}

// applyDiscount records the discount on a new order and takes it off the
// total. The discount only ever comes off printing, which is part of the
// total, so the total can't go below zero. The order is marked as a
// student's only when the student rate is what it got, so staff are asked
// to check an ID only when it matters.
func applyDiscount(order *models.Order, student bool, discount pricing.Discount) {
	order.Student = student && discount.Kind == pricing.StudentDiscount && discount.Paisa > 0
	if discount.Paisa <= 0 {
		return
	}

	order.DiscountKind = new(discount.Kind)
	order.DiscountPercent = discount.Percent
	order.DiscountPaisa = min(discount.Paisa, order.TotalPaisa)
	order.TotalPaisa -= order.DiscountPaisa
}

// SaveDiscounts replaces a shop's bulk tiers and student rate. Like
// SavePrices, it locks the shop first, so orders being placed are priced
// from the old discounts or the new ones, never a mix.
func SaveDiscounts(ctx context.Context, shop models.Shop, discounts pricing.Discounts) error {
	if err := discounts.Validate(); err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.Shop]().WhereEq("id", shop.ID).LockForUpdate().First(ctx)
		if err != nil {
			return fmt.Errorf("save discounts: lock shop: %w", err)
		}
		if err := model.Update(ctx, &locked, db.Values{"student_discount_percent": discounts.StudentPercent}); err != nil {
			return fmt.Errorf("save discounts: %w", err)
		}
		if _, err := model.Query[models.DiscountTier]().WhereEq("shop_id", shop.ID).Delete(ctx); err != nil {
			return fmt.Errorf("save discounts: %w", err)
		}

		tiers := make([]models.DiscountTier, 0, len(discounts.Tiers))
		for _, tier := range discounts.Sorted() {
			tiers = append(tiers, models.DiscountTier{ShopID: shop.ID, MinPages: tier.MinPages, Percent: tier.Percent})
		}
		if len(tiers) == 0 {
			return nil
		}

		return model.CreateMany(ctx, tiers)
	})
}
