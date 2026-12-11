package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/nepalidate"
	"app/support/pricing"
)

// Udharo (credit) accounts. An order charged to an account is settled as
// far as the order goes (payment method ACCOUNT): it counts as a sale on the
// day it was placed, and the customer owes the amount on their account. The
// balance is never stored; it is the sum of the account's ledger entries.

var (
	// ErrAccountArchived means the account was closed and takes no new
	// charges.
	ErrAccountArchived = errors.New("this account is closed")
	// ErrOverCreditLimit means the charge would take the account past its
	// credit limit.
	ErrOverCreditLimit = errors.New("this would take the account over its credit limit")
	// ErrNotChargeable means the order is paid, cancelled or already on an
	// account.
	ErrNotChargeable = errors.New("only an unpaid order that isn't cancelled can go on an account")
	// ErrNotOnAccount means the order isn't charged to an account.
	ErrNotOnAccount = errors.New("this order isn't on an account")
)

// AccountBalance is what an account owes now, in paisa. A negative balance
// is money the shop holds for the customer.
func AccountBalance(ctx context.Context, accountID int64) (int64, error) {
	return model.Query[models.CreditEntry]().WhereEq("credit_account_id", accountID).Sum[int64](ctx, "amount_paisa")
}

// AccountBalances is the balance of each of a shop's accounts, by account ID.
func AccountBalances(ctx context.Context, shopID int64) (map[int64]int64, error) {
	type row struct {
		ID      int64 `db:"credit_account_id"`
		Balance int64 `db:"balance"`
	}
	rows, err := db.Select[row](ctx, `select credit_account_id, coalesce(sum(amount_paisa), 0)::bigint as balance
		from credit_entries where shop_id = ? group by credit_account_id`, shopID)
	if err != nil {
		return nil, err
	}

	balances := make(map[int64]int64, len(rows))
	for _, r := range rows {
		balances[r.ID] = r.Balance
	}

	return balances, nil
}

// lockAccount locks one of a shop's accounts, so charges and payments to it
// are checked against the limit one at a time.
func lockAccount(ctx context.Context, shopID, accountID int64) (models.CreditAccount, error) {
	return model.Query[models.CreditAccount]().WhereEq("shop_id", shopID).WhereEq("id", accountID).LockForUpdate().First(ctx)
}

// ChargeOrderToAccount puts an unpaid order on a credit account: the order
// is settled with method ACCOUNT and the account gets a charge for its
// total. The order is locked first, then the account.
func ChargeOrderToAccount(ctx context.Context, order models.Order, accountID int64, userID *int64) (models.Order, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.Order]().WhereEq("id", order.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		order = locked
		if order.PaymentStatus != models.Unpaid || order.Status == models.Cancelled || order.CreditAccountID != nil {
			return ErrNotChargeable
		}

		account, err := lockAccount(ctx, order.ShopID, accountID)
		if err != nil {
			return err
		}
		if account.ArchivedAt != nil {
			return ErrAccountArchived
		}

		balance, err := AccountBalance(ctx, account.ID)
		if err != nil {
			return err
		}
		after, err := pricing.Add(balance, order.TotalPaisa)
		if err != nil {
			return err
		}
		if account.CreditLimitPaisa > 0 && after > account.CreditLimitPaisa {
			return ErrOverCreditLimit
		}

		if order.TotalPaisa > 0 {
			entry := models.CreditEntry{
				ShopID:          order.ShopID,
				CreditAccountID: account.ID,
				OrderID:         new(order.ID),
				Kind:            models.CreditCharge,
				AmountPaisa:     order.TotalPaisa,
				Note:            "Order " + order.Code,
				UserID:          userID,
			}
			if err := model.Create(ctx, &entry); err != nil {
				return err
			}
		}

		return model.Update(ctx, &order, db.Values{
			"payment_status":    models.Paid,
			"payment_method":    models.MethodAccount,
			"paid_at":           date.Now(ctx),
			"credit_account_id": account.ID,
		})
	})

	return order, err
}

// reverseAccountCharge takes a locked order's charge back off its account.
// It must run inside a transaction that holds the order's row lock.
func reverseAccountCharge(ctx context.Context, order models.Order, note string, userID *int64) error {
	if order.CreditAccountID == nil {
		return ErrNotOnAccount
	}
	if _, err := lockAccount(ctx, order.ShopID, *order.CreditAccountID); err != nil {
		return err
	}

	charged, err := model.Query[models.CreditEntry]().
		WhereEq("credit_account_id", *order.CreditAccountID).
		WhereEq("order_id", order.ID).
		Sum[int64](ctx, "amount_paisa")
	if err != nil {
		return err
	}
	if charged <= 0 {
		return nil
	}

	entry := models.CreditEntry{
		ShopID:          order.ShopID,
		CreditAccountID: *order.CreditAccountID,
		OrderID:         new(order.ID),
		Kind:            models.CreditReversal,
		AmountPaisa:     -charged,
		Note:            note,
		UserID:          userID,
	}

	return model.Create(ctx, &entry)
}

// TakeOrderOffAccount undoes ChargeOrderToAccount: the charge is reversed
// and the order is unpaid again, to be paid at the counter.
func TakeOrderOffAccount(ctx context.Context, order models.Order, userID *int64) (models.Order, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.Order]().WhereEq("id", order.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		order = locked
		if order.CreditAccountID == nil {
			return ErrNotOnAccount
		}
		if order.Status == models.Cancelled {
			return ErrNotChargeable
		}
		if err := reverseAccountCharge(ctx, order, "Order "+order.Code+" taken off the account", userID); err != nil {
			return err
		}

		return model.Update(ctx, &order, db.Values{
			"payment_status":    models.Unpaid,
			"payment_method":    models.MethodCounter,
			"paid_at":           nil,
			"credit_account_id": nil,
		})
	})

	return order, err
}

// OrderCancelled credits the account of a cancelled order that was on one,
// so the customer isn't billed for work that wasn't done. It runs inside the
// status change's transaction, with the order locked. The order keeps its
// account link as a record.
func OrderCancelled(ctx context.Context, order models.Order, userID *int64) error {
	if order.CreditAccountID == nil {
		return nil
	}

	return reverseAccountCharge(ctx, order, "Order "+order.Code+" cancelled", userID)
}

// RecordAccountPayment records money a credit customer paid towards their
// balance.
func RecordAccountPayment(ctx context.Context, shopID, accountID, amountPaisa int64, method, note string, userID *int64) (models.CreditEntry, error) {
	var entry models.CreditEntry
	if amountPaisa <= 0 {
		return entry, fmt.Errorf("record account payment: amount must be positive")
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		account, err := lockAccount(ctx, shopID, accountID)
		if err != nil {
			return err
		}

		entry = models.CreditEntry{
			ShopID:          shopID,
			CreditAccountID: account.ID,
			Kind:            models.CreditPayment,
			AmountPaisa:     -amountPaisa,
			Method:          method,
			Note:            note,
			UserID:          userID,
		}

		return model.Create(ctx, &entry)
	})

	return entry, err
}

// StatementLine is one ledger entry on a statement, with the balance after
// it.
type StatementLine struct {
	models.CreditEntry
	Day          NepaliDay `json:"day"`
	OrderCode    string    `json:"order_code"`
	BalancePaisa int64     `json:"balance_paisa"`
}

// Statement is one account's entries over a BS month.
type Statement struct {
	Year           int             `json:"year"`
	Month          int             `json:"month"`
	MonthName      string          `json:"month_name"`
	From           string          `json:"from"`
	To             string          `json:"to"`
	OpeningPaisa   int64           `json:"opening_paisa"`
	ChargesPaisa   int64           `json:"charges_paisa"`
	PaymentsPaisa  int64           `json:"payments_paisa"`
	ClosingPaisa   int64           `json:"closing_paisa"`
	Lines          []StatementLine `json:"lines"`
	PreviousMonth  string          `json:"previous_month"`
	NextMonth      string          `json:"next_month"`
	CurrentMonthBS string          `json:"current_month"`
}

// BuildStatement lists an account's entries over BS month (year, month),
// counted in Nepal time, with the balance carried in from before it.
func BuildStatement(ctx context.Context, account models.CreditAccount, year, month int) (Statement, error) {
	firstAD, lastAD, err := nepalidate.MonthRange(year, month)
	if err != nil {
		return Statement{}, err
	}
	start := time.Date(firstAD.Year(), firstAD.Month(), firstAD.Day(), 0, 0, 0, 0, ShopLocation).UTC()
	end := time.Date(lastAD.Year(), lastAD.Month(), lastAD.Day(), 0, 0, 0, 0, ShopLocation).AddDate(0, 0, 1).UTC()

	opening, err := model.Query[models.CreditEntry]().
		WhereEq("credit_account_id", account.ID).
		WhereLt("created_at", start).
		Sum[int64](ctx, "amount_paisa")
	if err != nil {
		return Statement{}, err
	}

	entries, err := model.Query[models.CreditEntry]().
		WhereEq("credit_account_id", account.ID).
		WhereGe("created_at", start).
		WhereLt("created_at", end).
		OrderBy("created_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return Statement{}, err
	}

	codes := map[string]string{}
	orderIDs := []any{}
	for _, entry := range entries {
		if entry.OrderID != nil {
			orderIDs = append(orderIDs, *entry.OrderID)
		}
	}
	if len(orderIDs) > 0 {
		orders, err := model.Query[models.Order]().WhereEq("shop_id", account.ShopID).WhereIn("id", orderIDs).Get(ctx)
		if err != nil {
			return Statement{}, err
		}
		for _, order := range orders {
			codes[order.ID.String()] = order.Code
		}
	}

	statement := Statement{
		Year:         year,
		Month:        month,
		MonthName:    nepalidate.MonthNames[month-1],
		From:         firstAD.Format(time.DateOnly),
		To:           lastAD.Format(time.DateOnly),
		OpeningPaisa: opening,
		Lines:        make([]StatementLine, 0, len(entries)),
	}
	balance := opening
	for _, entry := range entries {
		balance += entry.AmountPaisa
		if entry.AmountPaisa > 0 {
			statement.ChargesPaisa += entry.AmountPaisa
		} else {
			statement.PaymentsPaisa -= entry.AmountPaisa
		}
		line := StatementLine{CreditEntry: entry, Day: DayOf(entry.CreatedAt), BalancePaisa: balance}
		if entry.OrderID != nil {
			line.OrderCode = codes[entry.OrderID.String()]
		}
		statement.Lines = append(statement.Lines, line)
	}
	statement.ClosingPaisa = balance

	prevYear, prevMonth := year, month-1
	if prevMonth == 0 {
		prevYear, prevMonth = year-1, 12
	}
	nextYear, nextMonth := year, month+1
	if nextMonth == 13 {
		nextYear, nextMonth = year+1, 1
	}
	if _, err := nepalidate.DaysInMonth(prevYear, prevMonth); err == nil {
		statement.PreviousMonth = fmt.Sprintf("%d-%02d", prevYear, prevMonth)
	}
	if _, err := nepalidate.DaysInMonth(nextYear, nextMonth); err == nil {
		statement.NextMonth = fmt.Sprintf("%d-%02d", nextYear, nextMonth)
	}
	if today, err := nepalidate.FromAD(nepalNow(ctx)); err == nil {
		statement.CurrentMonthBS = fmt.Sprintf("%d-%02d", today.Year, today.Month)
	}

	return statement, nil
}

// AccountOption is an open account staff may charge an order to.
type AccountOption struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Organisation string `json:"organisation"`
	BalancePaisa int64  `json:"balance_paisa"`
	LimitPaisa   int64  `json:"credit_limit_paisa"`
}

// StaffPayment is the payment part of the staff order page.
type StaffPayment struct {
	// Account is the credit account the order is charged to, if any.
	Account *AccountOption `json:"account"`
	// Accounts are the shop's open accounts, offered when the order can
	// still go on one.
	Accounts []AccountOption `json:"accounts"`
	// Attempts are the order's eSewa and Khalti payments, newest first.
	Attempts []models.Payment `json:"attempts"`
	Methods  []string         `json:"methods"`
}

// StaffPaymentOf builds the staff order page's payment prop:
//
//	"payment": actions.StaffPaymentOf(order),
func StaffPaymentOf(order models.Order) func(context.Context) (StaffPayment, error) {
	return func(ctx context.Context) (StaffPayment, error) {
		result := StaffPayment{Accounts: []AccountOption{}, Methods: models.ManualPaymentMethods}

		attempts, err := model.Query[models.Payment]().WhereEq("order_id", order.ID).Latest("created_at").Limit(20).Get(ctx)
		if err != nil {
			return result, err
		}
		result.Attempts = attempts

		accounts, err := model.Query[models.CreditAccount]().WhereEq("shop_id", order.ShopID).OrderBy("name").OrderBy("id").Get(ctx)
		if err != nil {
			return result, err
		}
		balances, err := AccountBalances(ctx, order.ShopID)
		if err != nil {
			return result, err
		}

		chargeable := order.PaymentStatus == models.Unpaid && order.Status != models.Cancelled && order.CreditAccountID == nil
		for _, account := range accounts {
			option := AccountOption{
				ID:           account.ID,
				Name:         account.Name,
				Organisation: account.Organisation,
				BalancePaisa: balances[account.ID],
				LimitPaisa:   account.CreditLimitPaisa,
			}
			if order.CreditAccountID != nil && *order.CreditAccountID == account.ID {
				result.Account = &option
			}
			if chargeable && account.ArchivedAt == nil {
				result.Accounts = append(result.Accounts, option)
			}
		}

		return result, nil
	}
}
