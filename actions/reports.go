package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// ShopTimeZone is where every Chhapo shop trades. The app has no per-shop
// time zone setting yet, so reports and order history count days in Nepal
// time rather than in UTC, which the database stores.
const ShopTimeZone = "Asia/Kathmandu"

// ShopLocation is [ShopTimeZone] loaded once. The date package embeds the
// zone database, so this works in a container without zoneinfo.
var ShopLocation = mustLoadLocation(ShopTimeZone)

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("load time zone %s: %v", name, err))
	}

	return loc
}

// MaxReportDays caps how many days one report covers.
const MaxReportDays = 366

// DateRange is a span of whole days in the shop's time zone, both ends
// included.
type DateRange struct {
	From date.Date
	To   date.Date
}

// Bounds returns the UTC instants that start the first day and end the last,
// for comparing with created_at columns, which hold UTC.
func (r DateRange) Bounds() (time.Time, time.Time) {
	return r.From.In(ShopLocation).UTC(), r.To.AddDays(1).In(ShopLocation).UTC()
}

// Days lists every day in the range in order.
func (r DateRange) Days() []date.Date {
	days := []date.Date{}
	for d := r.From; !d.After(r.To); d = d.AddDays(1) {
		days = append(days, d)
	}

	return days
}

// ParseDateRange reads a from/to pair as typed in a URL (YYYY-MM-DD). A
// missing or unreadable end falls back to the last defaultDays days ending
// today, a reversed range is swapped, and a range longer than
// [MaxReportDays] is cut to that many days ending at to.
func ParseDateRange(ctx context.Context, from, to string, defaultDays int) DateRange {
	today := date.TodayIn(ctx, ShopLocation)

	end, err := date.Parse(to)
	if err != nil {
		end = today
	}
	start, err := date.Parse(from)
	if err != nil {
		start = end.AddDays(-(defaultDays - 1))
	}
	if start.After(end) {
		start, end = end, start
	}
	if start.DaysUntil(end) >= MaxReportDays {
		start = end.AddDays(-(MaxReportDays - 1))
	}

	return DateRange{From: start, To: end}
}

// ReportDay holds one day's order totals. Amounts are in paisa.
type ReportDay struct {
	Day          string `json:"day" db:"day"`
	Orders       int64  `json:"orders" db:"orders"`
	Collected    int64  `json:"collected" db:"collected"`
	Cancelled    int64  `json:"cancelled" db:"cancelled"`
	RevenuePaisa int64  `json:"revenue_paisa" db:"revenue_paisa"`
	UnpaidPaisa  int64  `json:"unpaid_paisa" db:"unpaid_paisa"`
	// ExpensesPaisa is what the shop recorded spending that day, and
	// ProfitPaisa the revenue less those expenses (see report_business.go).
	ExpensesPaisa int64 `json:"expenses_paisa" db:"-"`
	ProfitPaisa   int64 `json:"profit_paisa" db:"-"`
}

// ReportBreakdown is what one paper size and colour printed. Kind is
// "document" for files, counted in pages (pages × copies), or "photo_sheet"
// for colour photo sheets, counted in sheets.
type ReportBreakdown struct {
	Kind        string `json:"kind" db:"kind"`
	PaperSize   string `json:"paper_size" db:"paper_size"`
	ColorMode   string `json:"color_mode" db:"color_mode"`
	Orders      int64  `json:"orders" db:"orders"`
	Pages       int64  `json:"pages" db:"pages"`
	AmountPaisa int64  `json:"amount_paisa" db:"amount_paisa"`
}

// Report sums a shop's orders over a date range.
type Report struct {
	From      string            `json:"from"`
	To        string            `json:"to"`
	TimeZone  string            `json:"time_zone"`
	Totals    ReportDay         `json:"totals"`
	Days      []ReportDay       `json:"days"`
	Breakdown []ReportBreakdown `json:"breakdown"`
	// Insights are the busy hours and popular choices.
	Insights ReportInsights `json:"insights"`
}

// An order counts on the day it was placed, in the shop's time zone.
//
//   - orders: every order placed that day, whatever its status
//   - collected / cancelled: those orders now in that status
//   - revenue: the total of those orders marked PAID, cancelled ones left
//     out (a cancelled order was never printed; its money went back)
//   - unpaid: the total of those orders still UNPAID and not cancelled
const reportDaysSQL = `
select
	to_char((created_at at time zone 'UTC') at time zone ?::text, 'YYYY-MM-DD') as day,
	count(*)::bigint as orders,
	count(*) filter (where status = 'COLLECTED')::bigint as collected,
	count(*) filter (where status = 'CANCELLED')::bigint as cancelled,
	coalesce(sum(total_paisa) filter (where payment_status = 'PAID' and status <> 'CANCELLED'), 0)::bigint as revenue_paisa,
	coalesce(sum(total_paisa) filter (where payment_status = 'UNPAID' and status <> 'CANCELLED'), 0)::bigint as unpaid_paisa
from orders
where shop_id = ? and created_at >= ? and created_at < ?
group by 1
order by 1`

// Cancelled orders were never printed, so they're left out of what was
// printed.
const reportBreakdownSQL = `
select kind, paper_size, color_mode, orders, pages, amount_paisa from (
	select
		'document' as kind,
		o.paper_size,
		i.color_mode,
		count(distinct o.id)::bigint as orders,
		coalesce(sum(i.page_count * i.copies), 0)::bigint as pages,
		coalesce(sum(i.subtotal_paisa), 0)::bigint as amount_paisa
	from order_items i
	join orders o on o.id = i.order_id
	where o.shop_id = ? and o.created_at >= ? and o.created_at < ?
		and o.status <> 'CANCELLED' and i.kind = 'document'
	group by o.paper_size, i.color_mode

	union all

	select
		'photo_sheet' as kind,
		paper_size,
		'COLOR' as color_mode,
		count(*)::bigint as orders,
		coalesce(sum(collage_sheets), 0)::bigint as pages,
		coalesce(sum(collage_paisa), 0)::bigint as amount_paisa
	from orders
	where shop_id = ? and created_at >= ? and created_at < ?
		and status <> 'CANCELLED' and collage_sheets > 0
	group by paper_size
) breakdown
order by
	kind,
	case paper_size when 'A4' then 1 when 'A3' then 2 else 3 end,
	color_mode`

// BuildReport aggregates one shop's orders over a date range. Every day in
// the range gets a row, so days without orders show as zeros.
func BuildReport(ctx context.Context, shopID int64, span DateRange) (Report, error) {
	start, end := span.Bounds()

	rows, err := db.Select[ReportDay](ctx, reportDaysSQL, ShopTimeZone, shopID, start, end)
	if err != nil {
		return Report{}, fmt.Errorf("report: days: %w", err)
	}

	breakdown, err := db.Select[ReportBreakdown](ctx, reportBreakdownSQL, shopID, start, end, shopID, start, end)
	if err != nil {
		return Report{}, fmt.Errorf("report: breakdown: %w", err)
	}

	byDay := make(map[string]ReportDay, len(rows))
	for _, row := range rows {
		byDay[row.Day] = row
	}

	report := Report{
		From:      span.From.String(),
		To:        span.To.String(),
		TimeZone:  ShopTimeZone,
		Totals:    ReportDay{Day: "total"},
		Breakdown: breakdown,
	}
	for _, d := range span.Days() {
		day, ok := byDay[d.String()]
		if !ok {
			day = ReportDay{Day: d.String()}
		}
		report.Days = append(report.Days, day)

		report.Totals.Orders += day.Orders
		report.Totals.Collected += day.Collected
		report.Totals.Cancelled += day.Cancelled
		report.Totals.RevenuePaisa += day.RevenuePaisa
		report.Totals.UnpaidPaisa += day.UnpaidPaisa
	}

	if err := addBusiness(ctx, shopID, span, &report); err != nil {
		return Report{}, err
	}

	return report, nil
}
