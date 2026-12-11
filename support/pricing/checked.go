package pricing

import (
	"errors"
	"math"
)

// ErrTooLarge means an amount would not fit in an int64 of paisa, which only
// a typo or a crafted request can cause.
var ErrTooLarge = errors.New("pricing: the amount is too large")

// Mul multiplies two non-negative amounts, refusing a negative input or a
// result that overflows.
func Mul(a, b int64) (int64, error) {
	if a < 0 || b < 0 {
		return 0, ErrTooLarge
	}
	if a != 0 && b > math.MaxInt64/a {
		return 0, ErrTooLarge
	}

	return a * b, nil
}

// Add sums non-negative amounts, refusing a negative input or a total that
// overflows.
func Add(amounts ...int64) (int64, error) {
	total := int64(0)
	for _, amount := range amounts {
		if amount < 0 || amount > math.MaxInt64-total {
			return 0, ErrTooLarge
		}
		total += amount
	}

	return total, nil
}

// ServiceCost is one service line: the unit price times the quantity.
func ServiceCost(unitPaisa, quantity int64) (int64, error) {
	if quantity < 1 {
		return 0, errors.New("pricing: a service needs a quantity of at least one")
	}

	return Mul(unitPaisa, quantity)
}
