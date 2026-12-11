package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// ReportInsights shows when a shop is busy and what customers ask for, over
// the report's date range. Hours and weekdays are in Nepal time.
type ReportInsights struct {
	// Hours counts the orders placed in each hour of the day, 0 to 23.
	Hours []int64 `json:"hours"`
	// Weekdays counts the orders placed on each day of the week, Sunday
	// (0) to Saturday (6).
	Weekdays []int64 `json:"weekdays"`
	// Options are the most printed paper, colour and sides choices.
	Options []PrintOption `json:"options"`
	// Bindings count the copies bound each way.
	Bindings []BindingChoice `json:"bindings"`
	// Services are the most sold services, by amount.
	Services []ServiceSale `json:"services"`
	// Online and Counter count the orders from each source.
	Online  int64 `json:"online"`
	Counter int64 `json:"counter"`
	// DiscountPaisa is what bulk and student discounts took off.
	DiscountPaisa int64 `json:"discount_paisa"`
	// StudentOrders counts the orders that got the student rate.
	StudentOrders int64 `json:"student_orders"`
}

type PrintOption struct {
	PaperSize string `json:"paper_size" db:"paper_size"`
	ColorMode string `json:"color_mode" db:"color_mode"`
	Sides     string `json:"sides" db:"sides"`
	Files     int64  `json:"files" db:"files"`
	Pages     int64  `json:"pages" db:"pages"`
}

type BindingChoice struct {
	Binding string `json:"binding" db:"binding"`
	Copies  int64  `json:"copies" db:"copies"`
}

type ServiceSale struct {
	Name        string `json:"name" db:"name"`
	Unit        string `json:"unit" db:"unit"`
	Quantity    int64  `json:"quantity" db:"quantity"`
	AmountPaisa int64  `json:"amount_paisa" db:"amount_paisa"`
}

type hourCount struct {
	Slot   int64 `db:"slot"`
	Orders int64 `db:"orders"`
}

type dayAmount struct {
	Day         string `db:"day"`
	AmountPaisa int64  `db:"amount_paisa"`
}

type orderMix struct {
	Online        int64 `db:"online"`
	Counter       int64 `db:"counter"`
	DiscountPaisa int64 `db:"discount_paisa"`
	StudentOrders int64 `db:"student_orders"`
}

// Every order placed counts towards the busy hours, whatever became of it;
// what was printed and sold leaves cancelled orders out, as the rest of the
// report does.
const (
	ordersByHourSQL = `
select extract(hour from (created_at at time zone 'UTC') at time zone ?::text)::bigint as slot, count(*)::bigint as orders
from orders
where shop_id = ? and created_at >= ? and created_at < ?
group by 1`

	ordersByWeekdaySQL = `
select extract(dow from (created_at at time zone 'UTC') at time zone ?::text)::bigint as slot, count(*)::bigint as orders
from orders
where shop_id = ? and created_at >= ? and created_at < ?
group by 1`

	printOptionsSQL = `
select o.paper_size, i.color_mode, i.sides, count(*)::bigint as files, coalesce(sum(i.page_count * i.copies), 0)::bigint as pages
from order_items i
join orders o on o.id = i.order_id
where o.shop_id = ? and o.created_at >= ? and o.created_at < ?
	and o.status <> 'CANCELLED' and i.kind = 'document'
group by o.paper_size, i.color_mode, i.sides
order by pages desc, files desc
limit 8`

	bindingsSQL = `
select i.binding, coalesce(sum(i.copies), 0)::bigint as copies
from order_items i
join orders o on o.id = i.order_id
where o.shop_id = ? and o.created_at >= ? and o.created_at < ?
	and o.status <> 'CANCELLED' and i.kind = 'document' and i.binding <> 'NONE'
group by i.binding
order by copies desc`

	servicesSQL = `
select l.name, l.unit, coalesce(sum(l.quantity), 0)::bigint as quantity, coalesce(sum(l.subtotal_paisa), 0)::bigint as amount_paisa
from order_service_lines l
join orders o on o.id = l.order_id
where o.shop_id = ? and o.created_at >= ? and o.created_at < ?
	and o.status <> 'CANCELLED'
group by l.name, l.unit
order by amount_paisa desc, quantity desc
limit 10`

	orderMixSQL = `
select
	count(*) filter (where source = 'online')::bigint as online,
	count(*) filter (where source = 'counter')::bigint as counter,
	coalesce(sum(discount_paisa) filter (where status <> 'CANCELLED'), 0)::bigint as discount_paisa,
	count(*) filter (where student and status <> 'CANCELLED')::bigint as student_orders
from orders
where shop_id = ? and created_at >= ? and created_at < ?`

	// Expenses are dated by the day the money was spent, already in Nepal
	// time.
	expensesByDaySQL = `
select to_char(spent_on, 'YYYY-MM-DD') as day, coalesce(sum(amount_paisa), 0)::bigint as amount_paisa
from expenses
where shop_id = ? and spent_on >= ? and spent_on <= ?
group by 1`
)

// addBusiness adds the shop's expenses and profit to each day and the
// totals, and the busy hours and popular choices.
func addBusiness(ctx context.Context, shopID int64, span DateRange, report *Report) error {
	if err := addExpenses(ctx, shopID, span, report); err != nil {
		return err
	}

	insights, err := BuildInsights(ctx, shopID, span)
	if err != nil {
		return err
	}
	report.Insights = insights

	return nil
}

func addExpenses(ctx context.Context, shopID int64, span DateRange, report *Report) error {
	rows, err := db.Select[dayAmount](ctx, expensesByDaySQL, shopID, span.From, span.To)
	if err != nil {
		return fmt.Errorf("report: expenses: %w", err)
	}

	byDay := make(map[string]int64, len(rows))
	for _, row := range rows {
		byDay[row.Day] = row.AmountPaisa
	}

	report.Totals.ExpensesPaisa = 0
	for i := range report.Days {
		day := &report.Days[i]
		day.ExpensesPaisa = byDay[day.Day]
		day.ProfitPaisa = day.RevenuePaisa - day.ExpensesPaisa
		report.Totals.ExpensesPaisa += day.ExpensesPaisa
	}
	report.Totals.ProfitPaisa = report.Totals.RevenuePaisa - report.Totals.ExpensesPaisa

	return nil
}

// BuildInsights works out a shop's busy hours and popular choices over a
// date range.
func BuildInsights(ctx context.Context, shopID int64, span DateRange) (ReportInsights, error) {
	start, end := span.Bounds()
	insights := ReportInsights{
		Hours:    make([]int64, 24),
		Weekdays: make([]int64, 7),
	}

	hours, err := db.Select[hourCount](ctx, ordersByHourSQL, ShopTimeZone, shopID, start, end)
	if err != nil {
		return insights, fmt.Errorf("report: hours: %w", err)
	}
	for _, h := range hours {
		if h.Slot >= 0 && h.Slot < 24 {
			insights.Hours[h.Slot] = h.Orders
		}
	}

	weekdays, err := db.Select[hourCount](ctx, ordersByWeekdaySQL, ShopTimeZone, shopID, start, end)
	if err != nil {
		return insights, fmt.Errorf("report: weekdays: %w", err)
	}
	for _, d := range weekdays {
		if d.Slot >= 0 && d.Slot < 7 {
			insights.Weekdays[d.Slot] = d.Orders
		}
	}

	if insights.Options, err = db.Select[PrintOption](ctx, printOptionsSQL, shopID, start, end); err != nil {
		return insights, fmt.Errorf("report: options: %w", err)
	}
	if insights.Bindings, err = db.Select[BindingChoice](ctx, bindingsSQL, shopID, start, end); err != nil {
		return insights, fmt.Errorf("report: bindings: %w", err)
	}
	if insights.Services, err = db.Select[ServiceSale](ctx, servicesSQL, shopID, start, end); err != nil {
		return insights, fmt.Errorf("report: services: %w", err)
	}

	mix, err := db.Select[orderMix](ctx, orderMixSQL, shopID, start, end)
	if err != nil {
		return insights, fmt.Errorf("report: sources: %w", err)
	}
	if len(mix) == 1 {
		insights.Online, insights.Counter = mix[0].Online, mix[0].Counter
		insights.DiscountPaisa, insights.StudentOrders = mix[0].DiscountPaisa, mix[0].StudentOrders
	}

	return insights, nil
}
