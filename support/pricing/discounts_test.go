package pricing

import (
	"errors"
	"math"
	"testing"
)

func TestTheHighestBulkTierReachedApplies(t *testing.T) {
	d := Discounts{Tiers: []DiscountTier{{MinPages: 500, Percent: 15}, {MinPages: 100, Percent: 10}}}

	cases := []struct {
		pages, want int64
	}{
		{99, 0}, {100, 10}, {499, 10}, {500, 15}, {10_000, 15},
	}
	for _, c := range cases {
		if got := d.BulkPercent(c.pages); got != c.want {
			t.Errorf("BulkPercent(%d) = %d, want %d", c.pages, got, c.want)
		}
	}
}

func TestDiscountsNeverAddUp(t *testing.T) {
	d := Discounts{Tiers: []DiscountTier{{MinPages: 100, Percent: 10}}, StudentPercent: 20}

	got, err := d.Apply(150, 30_000, true)
	if err != nil || got != (Discount{Kind: StudentDiscount, Percent: 20, Paisa: 6_000}) {
		t.Fatalf("student with 150 pages = %+v, %v", got, err)
	}

	got, err = d.Apply(150, 30_000, false)
	if err != nil || got != (Discount{Kind: BulkDiscount, Percent: 10, Paisa: 3_000}) {
		t.Fatalf("150 pages = %+v, %v", got, err)
	}

	got, err = d.Apply(10, 2_000, false)
	if err != nil || got != (Discount{}) {
		t.Fatalf("10 pages = %+v, %v", got, err)
	}
}

func TestATieGoesToTheBulkTier(t *testing.T) {
	d := Discounts{Tiers: []DiscountTier{{MinPages: 100, Percent: 10}}, StudentPercent: 10}

	got, _ := d.Apply(100, 20_000, true)
	if got.Kind != BulkDiscount {
		t.Fatalf("kind = %q, want bulk", got.Kind)
	}
}

func TestTheDiscountIsRoundedDown(t *testing.T) {
	d := Discounts{StudentPercent: 15}

	// 15% of Rs 3.33 is 49.95 paisa: the customer gets 49.
	got, _ := d.Apply(1, 333, true)
	if got.Paisa != 49 {
		t.Fatalf("paisa = %d, want 49", got.Paisa)
	}
}

func TestAHugeOrderCantOverflowTheDiscount(t *testing.T) {
	d := Discounts{StudentPercent: 50}

	if _, err := d.Apply(1, math.MaxInt64/2, true); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestDiscountsAreValidated(t *testing.T) {
	bad := []Discounts{
		{StudentPercent: -1},
		{StudentPercent: 91},
		{Tiers: []DiscountTier{{MinPages: 1, Percent: 10}}},
		{Tiers: []DiscountTier{{MinPages: 100, Percent: 0}}},
		{Tiers: []DiscountTier{{MinPages: 100, Percent: 95}}},
		{Tiers: []DiscountTier{{MinPages: 100, Percent: 10}, {MinPages: 100, Percent: 20}}},
		{Tiers: make([]DiscountTier, MaxDiscountTiers+1)},
	}
	for _, d := range bad {
		if err := d.Validate(); !errors.Is(err, ErrBadDiscounts) {
			t.Errorf("Validate(%+v) = %v, want ErrBadDiscounts", d, err)
		}
	}

	good := Discounts{StudentPercent: 20, Tiers: []DiscountTier{{MinPages: 100, Percent: 10}, {MinPages: 500, Percent: 15}}}
	if err := good.Validate(); err != nil {
		t.Fatalf("Validate = %v", err)
	}
}

func TestPrintCostLeavesBindingOut(t *testing.T) {
	r := Defaults()

	got, err := r.PrintCost(A4, Item{Pages: 10, Copies: 2, Color: BlackAndWhite, Sides: SingleSided, Binding: SpiralBinding})
	if err != nil || got != 4_000 {
		t.Fatalf("PrintCost = %d, %v; want 4000", got, err)
	}
}
