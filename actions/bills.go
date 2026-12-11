package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/nepalidate"
)

// VATRatePercent is Nepal's VAT rate. Shop prices already include it.
const VATRatePercent = 13

// IssueBill gives an order its bill number the first time its receipt is
// printed, and returns the order as saved. The number runs per shop and per
// Nepali fiscal year (1 Shrawan to the end of Asar) of the day the bill is
// issued, so the first bill after Shrawan 1 is number 1 again.
//
// Numbers are handed out from bill_counters with one atomic upsert while
// the order's row is locked, so two staff printing at once get different
// numbers and an order never gets two. An order that is never printed takes
// no number, so cancelled walk-ins don't leave gaps.
func IssueBill(ctx context.Context, order models.Order) (models.Order, error) {
	if order.BillNumber != nil {
		return order, nil
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := model.Query[models.Order]().WhereEq("id", order.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		order = locked
		if order.BillNumber != nil {
			return nil
		}

		now := date.Now(ctx)
		today, err := nepalidate.FromAD(now.In(ShopLocation))
		if err != nil {
			return fmt.Errorf("issue bill: %w", err)
		}
		year := nepalidate.FiscalYear(today)

		number, err := db.SelectOne[int64](ctx, `insert into bill_counters (shop_id, fiscal_year, last_number, created_at, updated_at)
			values (?, ?, 1, now(), now())
			on conflict (shop_id, fiscal_year) do update set last_number = bill_counters.last_number + 1, updated_at = now()
			returning last_number`, order.ShopID, year)
		if err != nil {
			return fmt.Errorf("issue bill: number: %w", err)
		}

		return model.Update(ctx, &order, db.Values{
			"bill_number":      number,
			"bill_fiscal_year": year,
			"bill_issued_at":   now,
		})
	})

	return order, err
}

// IncludedVAT is the VAT inside a VAT-inclusive total, rounded to the
// nearest paisa: total × 13 / 113.
func IncludedVAT(totalPaisa int64) int64 {
	if totalPaisa <= 0 {
		return 0
	}

	return (totalPaisa*VATRatePercent + (100+VATRatePercent)/2) / (100 + VATRatePercent)
}

// NepaliDay describes one instant as a Nepal-time day in both calendars,
// such as {AD: "2026-12-11", BS: "2083-08-25", BSLong: "25 Mangsir 2083"}.
type NepaliDay struct {
	AD     string `json:"ad"`
	BS     string `json:"bs"`
	BSLong string `json:"bs_long"`
}

// DayOf gives an instant's day in Nepal time in AD and BS. BS is empty
// outside the converter's years.
func DayOf(instant time.Time) NepaliDay {
	local := instant.In(ShopLocation)
	day := NepaliDay{AD: local.Format("2006-01-02")}
	if bs, err := nepalidate.FromAD(local); err == nil {
		day.BS, day.BSLong = bs.String(), bs.Long()
	}

	return day
}
