package pricing_test

import (
	"testing"

	"app/support/pricing"
)

func TestItemCostChargesEveryPageAndOneBindingPerCopy(t *testing.T) {
	rates := pricing.Defaults()

	cost, err := rates.ItemCost(pricing.A4, pricing.Item{
		Pages: 10, Copies: 2, Color: pricing.BlackAndWhite, Sides: pricing.DoubleSided, Binding: pricing.SpiralBinding,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 10 pages x 2 copies x Rs 1.50, plus 2 spiral bindings at Rs 40...
	if want := int64(10*2*150 + 2*4000); cost != want {
		t.Fatalf("cost = %d, want %d", cost, want)
	}
}

func TestItemCostWithoutBinding(t *testing.T) {
	cost, err := pricing.Defaults().ItemCost(pricing.A3, pricing.Item{
		Pages: 3, Copies: 1, Color: pricing.FullColor, Sides: pricing.SingleSided, Binding: pricing.NoBinding,
	})
	if err != nil {
		t.Fatal(err)
	}

	if cost != 3*2500 {
		t.Fatalf("cost = %d, want %d", cost, 3*2500)
	}
}

func TestItemCostRejectsMissingRates(t *testing.T) {
	rates := pricing.Rates{PerPage: map[pricing.RateKey]int64{}}

	if _, err := rates.ItemCost(pricing.A4, pricing.Item{Pages: 1, Copies: 1, Color: pricing.BlackAndWhite, Sides: pricing.SingleSided}); err == nil {
		t.Fatal("expected an error for a missing rate")
	}
}

func TestCollageUsesOneSheetPerTwelvePhotos(t *testing.T) {
	cases := map[int]int64{0: 0, 1: 1, 12: 1, 13: 2, 24: 2, 25: 3}

	for photos, want := range cases {
		if got := pricing.CollageSheets(photos); got != want {
			t.Errorf("CollageSheets(%d) = %d, want %d", photos, got, want)
		}
	}

	sheets, cost, err := pricing.Defaults().CollageCost(pricing.A4, 13)
	if err != nil {
		t.Fatal(err)
	}
	if sheets != 2 || cost != 2*(1000+2000) {
		t.Fatalf("collage = %d sheets for %d, want 2 sheets for %d", sheets, cost, 2*(1000+2000))
	}
}
