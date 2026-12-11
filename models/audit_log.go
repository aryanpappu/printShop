package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

// AuditLog is one thing someone did in a shop or on the platform, such as
// moving an order, changing prices or signing in. Details never hold a
// customer's phone number, and IP keeps only the network part of an address.
type AuditLog struct {
	ID          int64                    `json:"id"`
	ShopID      *int64                   `json:"shop_id"`
	UserID      *int64                   `json:"user_id"`
	Action      string                   `json:"action"`
	SubjectType *string                  `json:"subject_type"`
	SubjectID   *string                  `json:"subject_id"`
	Details     *db.JSON[map[string]any] `json:"details"`
	IP          *string                  `json:"ip"`
	CreatedAt   time.Time                `json:"created_at"`
}

// ViewShopActivity lets a shop's owners read its activity log.
func ViewShopActivity(shop *Shop) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.WorksAt(shop.ID) && user.Role == Owner)
	}
}

// Expense is money a shop spent, such as paper or rent, for the profit
// report. Amounts are in paisa.
type Expense struct {
	ID          int64           `json:"id"`
	ShopID      int64           `json:"shop_id"`
	UserID      *int64          `json:"user_id"`
	SpentOn     date.Date       `json:"spent_on"`
	Category    ExpenseCategory `json:"category"`
	AmountPaisa int64           `json:"amount_paisa"`
	Note        *string         `json:"note"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type ExpenseCategory string

const (
	PaperExpense       ExpenseCategory = "paper"
	TonerExpense       ExpenseCategory = "toner"
	ElectricityExpense ExpenseCategory = "electricity"
	RentExpense        ExpenseCategory = "rent"
	SalaryExpense      ExpenseCategory = "salary"
	RepairsExpense     ExpenseCategory = "repairs"
	OtherExpense       ExpenseCategory = "other"
)

var ExpenseCategories = []ExpenseCategory{
	PaperExpense, TonerExpense, ElectricityExpense, RentExpense, SalaryExpense, RepairsExpense, OtherExpense,
}

// MaxExpensePaisa caps one expense at Rs 1 crore, so a typo can't break the
// report's totals.
const MaxExpensePaisa int64 = 1_000_000_000

// ManageExpenses lets a shop's owners record and see what it spends.
func ManageExpenses(shop *Shop) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.WorksAt(shop.ID) && user.Role == Owner)
	}
}
