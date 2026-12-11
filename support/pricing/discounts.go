package pricing

import (
	"errors"
	"fmt"
	"slices"
)

// Discounts are a shop's discounts on printing, set by its owner.
//
// The model is one percentage off the per-page printing charge of an
// order's documents. Binding, photo sheets and services are never
// discounted. A shop may offer two kinds:
//
//   - Bulk tiers, by the pages printed in one order (pages × copies across
//     all its documents): for example 100 pages or more, 10% off; 500 or
//     more, 15% off. The highest tier the order reaches applies.
//   - A student rate: a percentage off for a customer who says they're a
//     student and shows their ID at the counter.
//
// The two never add up: the order gets whichever percentage is larger. The
// discount is rounded down to the paisa, so it's never more than the
// percentage promised.
type Discounts struct {
	Tiers          []DiscountTier `json:"tiers"`
	StudentPercent int64          `json:"student_percent"`
}

// DiscountTier gives Percent off once an order prints at least MinPages pages.
type DiscountTier struct {
	MinPages int64 `json:"min_pages"`
	Percent  int64 `json:"percent"`
}

// Limits on what an owner may set.
const (
	MaxDiscountPercent = 90
	MinTierPages       = 2
	MaxTierPages       = 1_000_000
	MaxDiscountTiers   = 5
)

type DiscountKind string

const (
	BulkDiscount    DiscountKind = "bulk"
	StudentDiscount DiscountKind = "student"
)

// Discount is what one order was given. A zero Discount means none.
type Discount struct {
	Kind    DiscountKind `json:"kind"`
	Percent int64        `json:"percent"`
	Paisa   int64        `json:"paisa"`
}

// ErrBadDiscounts means an owner's discounts are out of range.
var ErrBadDiscounts = errors.New("pricing: invalid discounts")

// Validate checks the discounts an owner wants to save.
func (d Discounts) Validate() error {
	if d.StudentPercent < 0 || d.StudentPercent > MaxDiscountPercent {
		return fmt.Errorf("%w: the student discount must be between 0 and %d%%", ErrBadDiscounts, MaxDiscountPercent)
	}
	if len(d.Tiers) > MaxDiscountTiers {
		return fmt.Errorf("%w: at most %d bulk tiers", ErrBadDiscounts, MaxDiscountTiers)
	}

	seen := map[int64]bool{}
	for _, tier := range d.Tiers {
		if tier.MinPages < MinTierPages || tier.MinPages > MaxTierPages {
			return fmt.Errorf("%w: a bulk tier starts at %d to %d pages", ErrBadDiscounts, MinTierPages, MaxTierPages)
		}
		if tier.Percent < 1 || tier.Percent > MaxDiscountPercent {
			return fmt.Errorf("%w: a bulk tier's discount must be between 1 and %d%%", ErrBadDiscounts, MaxDiscountPercent)
		}
		if seen[tier.MinPages] {
			return fmt.Errorf("%w: two bulk tiers start at %d pages", ErrBadDiscounts, tier.MinPages)
		}
		seen[tier.MinPages] = true
	}

	return nil
}

// Sorted returns the tiers from the fewest pages up.
func (d Discounts) Sorted() []DiscountTier {
	tiers := slices.Clone(d.Tiers)
	slices.SortFunc(tiers, func(a, b DiscountTier) int {
		switch {
		case a.MinPages < b.MinPages:
			return -1
		case a.MinPages > b.MinPages:
			return 1
		default:
			return 0
		}
	})

	return tiers
}

// BulkPercent is the percentage of the highest tier pages reaches, or 0.
func (d Discounts) BulkPercent(pages int64) int64 {
	percent := int64(0)
	for _, tier := range d.Tiers {
		if pages >= tier.MinPages && tier.Percent > percent {
			percent = tier.Percent
		}
	}

	return percent
}

// Apply works out an order's discount from the pages it prints, what
// printing them costs (per-page charges only) and whether the customer is a
// student. The larger of the bulk and student percentages wins; a tie goes
// to the bulk tier, which needs no ID check.
func (d Discounts) Apply(pages, printPaisa int64, student bool) (Discount, error) {
	if pages < 0 || printPaisa < 0 {
		return Discount{}, ErrTooLarge
	}

	best := Discount{}
	if bulk := d.BulkPercent(pages); bulk > 0 {
		best = Discount{Kind: BulkDiscount, Percent: bulk}
	}
	if student && d.StudentPercent > best.Percent {
		best = Discount{Kind: StudentDiscount, Percent: d.StudentPercent}
	}
	if best.Percent == 0 || printPaisa == 0 {
		return Discount{}, nil
	}

	off, err := Mul(printPaisa, min(best.Percent, MaxDiscountPercent))
	if err != nil {
		return Discount{}, err
	}
	best.Paisa = off / 100

	return best, nil
}

// PrintCost is the per-page part of an item's cost: every printed page at
// the rate for its size, colour and sides, without binding.
func (r Rates) PrintCost(size PaperSize, item Item) (int64, error) {
	rate, ok := r.PerPage[RateKey{Size: size, Color: item.Color, Sides: item.Sides}]
	if !ok {
		return 0, fmt.Errorf("%w: %s %s %s", ErrNoRate, size, item.Color, item.Sides)
	}

	pages, err := Mul(item.Pages, item.Copies)
	if err != nil {
		return 0, err
	}

	return Mul(pages, rate)
}
