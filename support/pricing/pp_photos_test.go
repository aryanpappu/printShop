package pricing_test

import (
	"testing"

	"app/support/pricing"
)

func TestPPPhotoCostCountsSetsOfEight(t *testing.T) {
	cases := []struct{ perSheet, sheets, want int64 }{
		{8, 1, 15000},
		{16, 1, 30000},
		{16, 3, 90000},
		{8, 2, 30000},
	}
	for _, c := range cases {
		got, err := pricing.PPPhotoCost(15000, c.perSheet, c.sheets)
		if err != nil || got != c.want {
			t.Errorf("PPPhotoCost(15000, %d, %d) = %d, %v; want %d", c.perSheet, c.sheets, got, err, c.want)
		}
	}

	for _, bad := range [][2]int64{{12, 1}, {8, 0}, {0, 1}} {
		if _, err := pricing.PPPhotoCost(15000, bad[0], bad[1]); err == nil {
			t.Errorf("PPPhotoCost(15000, %d, %d) was accepted", bad[0], bad[1])
		}
	}
}
