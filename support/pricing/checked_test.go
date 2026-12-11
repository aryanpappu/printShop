package pricing

import (
	"errors"
	"math"
	"testing"
)

func TestMulRefusesOverflowAndNegatives(t *testing.T) {
	if got, err := Mul(2500, 12); err != nil || got != 30000 {
		t.Fatalf("Mul(2500, 12) = %d, %v", got, err)
	}
	if got, err := Mul(0, math.MaxInt64); err != nil || got != 0 {
		t.Fatalf("Mul(0, max) = %d, %v", got, err)
	}
	for _, pair := range [][2]int64{{math.MaxInt64, 2}, {1 << 32, 1 << 32}, {-1, 5}, {5, -1}} {
		if _, err := Mul(pair[0], pair[1]); !errors.Is(err, ErrTooLarge) {
			t.Fatalf("Mul(%d, %d) error = %v, want ErrTooLarge", pair[0], pair[1], err)
		}
	}
}

func TestAddRefusesOverflowAndNegatives(t *testing.T) {
	if got, err := Add(100, 200, 300); err != nil || got != 600 {
		t.Fatalf("Add = %d, %v", got, err)
	}
	if _, err := Add(math.MaxInt64, 1); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("Add overflow error = %v", err)
	}
	if _, err := Add(10, -1); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("Add negative error = %v", err)
	}
}

func TestServiceCostNeedsAQuantity(t *testing.T) {
	if got, err := ServiceCost(3000, 4); err != nil || got != 12000 {
		t.Fatalf("ServiceCost = %d, %v", got, err)
	}
	if _, err := ServiceCost(3000, 0); err == nil {
		t.Fatal("ServiceCost with no quantity should fail")
	}
}
