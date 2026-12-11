package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
)

// reportOrder creates an order without files straight in the database, placed
// at the given UTC time, for tests that only need its totals.
func reportOrder(t *testing.T, client *laraveltest.Client, shop models.Shop, code string, placed time.Time, change func(*models.Order)) models.Order {
	t.Helper()

	order := models.Order{
		ShopID:        shop.ID,
		Code:          code,
		CustomerName:  "Customer " + code,
		CustomerPhone: "",
		PaperSize:     "A4",
		Mode:          models.PerFile,
		TotalPaisa:    10_000,
	}
	if change != nil {
		change(&order)
	}
	if err := model.Create(client.Context(), &order); err != nil {
		t.Fatalf("create order: %v", err)
	}
	updateOrder(t, client, order, db.Values{"created_at": placed.UTC(), "updated_at": placed.UTC()})

	return order
}

func TestOnlyOwnersSeeReports(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	owner := ownerOf(client, shop)

	client.WithoutRedirects().Get("/staff/reports").AssertRedirect("/login")
	client.ActingAs(&staff).Get("/staff/reports").AssertForbidden()
	client.ActingAs(&staff).Get("/staff/reports.csv").AssertForbidden()

	client.ActingAs(&owner).Get("/staff/reports").
		AssertOK().
		AssertInertia("Staff/Reports").
		AssertProp("shop.id", shop.ID).
		AssertProp("report.time_zone", "Asia/Kathmandu").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("report.days", 7)
		})
}

func TestTheReportCountsDaysInNepalTime(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	owner := ownerOf(client, shop)

	// Nepal is UTC+5:45, so 18:30 UTC on the 9th is 00:15 on the 10th there.
	reportOrder(t, client, shop, "LATE9", time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC), nil)
	reportOrder(t, client, shop, "EARLY", time.Date(2026, 12, 9, 18, 30, 0, 0, time.UTC), func(o *models.Order) {
		o.Status = models.Collected
		o.PaymentStatus = models.Paid
		o.TotalPaisa = 12_550
	})
	reportOrder(t, client, shop, "UNPD1", time.Date(2026, 12, 10, 6, 0, 0, 0, time.UTC), func(o *models.Order) {
		o.TotalPaisa = 4_000
	})
	reportOrder(t, client, shop, "CNCL1", time.Date(2026, 12, 10, 7, 0, 0, 0, time.UTC), func(o *models.Order) {
		o.Status = models.Cancelled
		o.TotalPaisa = 9_900
	})
	reportOrder(t, client, shop, "DAY11", time.Date(2026, 12, 11, 4, 0, 0, 0, time.UTC), func(o *models.Order) {
		o.PaymentStatus = models.Paid
		o.TotalPaisa = 2_000
	})
	reportOrder(t, client, other, "OTHER", time.Date(2026, 12, 10, 6, 0, 0, 0, time.UTC), func(o *models.Order) {
		o.PaymentStatus = models.Paid
		o.TotalPaisa = 99_900
	})

	client.ActingAs(&owner).Get("/staff/reports?from=2026-12-10&to=2026-12-11").
		AssertOK().
		AssertProp("report.from", "2026-12-10").
		AssertProp("report.to", "2026-12-11").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("report.totals.orders", 4).
				Equals("report.totals.collected", 1).
				Equals("report.totals.cancelled", 1).
				Equals("report.totals.revenue_paisa", 14_550).
				Equals("report.totals.unpaid_paisa", 4_000).
				Count("report.days", 2).
				Equals("report.days.0.day", "2026-12-10").
				Equals("report.days.0.orders", 3).
				Equals("report.days.0.revenue_paisa", 12_550).
				Equals("report.days.1.day", "2026-12-11").
				Equals("report.days.1.orders", 1).
				Equals("report.days.1.revenue_paisa", 2_000)
		})
}

func TestTheReportFillsEmptyDaysAndFixesABadRange(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).Get("/staff/reports?from=2026-12-05&to=2026-12-01").
		AssertOK().
		AssertProp("report.from", "2026-12-01").
		AssertProp("report.to", "2026-12-05").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("report.days", 5).
				Equals("report.days.4.day", "2026-12-05").
				Equals("report.days.4.orders", 0).
				Equals("report.totals.orders", 0)
		})

	client.ActingAs(&owner).Get("/staff/reports?from=2020-01-01&to=2026-12-31").
		AssertOK().
		AssertProp("report.from", "2025-12-31").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("report.days", 366)
		})
}

func TestTheReportBreaksDownPagesByPaperAndColour(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	printed := placeOrder(t, client, shop, pdfFile("a.pdf", 3))
	cancelled := placeOrder(t, client, shop, pdfFile("b.pdf", 5))
	updateOrder(t, client, cancelled, db.Values{"status": models.Cancelled})

	client.ActingAs(&owner).Get("/staff/reports").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("report.breakdown", 1).
				Equals("report.breakdown.0.kind", "document").
				Equals("report.breakdown.0.paper_size", "A4").
				Equals("report.breakdown.0.color_mode", "BW").
				Equals("report.breakdown.0.orders", 1).
				Equals("report.breakdown.0.pages", 3).
				Equals("report.breakdown.0.amount_paisa", printed.TotalPaisa).
				Equals("report.totals.orders", 2).
				Equals("report.totals.cancelled", 1).
				Equals("report.totals.unpaid_paisa", printed.TotalPaisa)
		})
}

func TestOwnersCanDownloadTheReportAsCSV(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	reportOrder(t, client, shop, "PAID1", time.Date(2026, 12, 10, 6, 0, 0, 0, time.UTC), func(o *models.Order) {
		o.PaymentStatus = models.Paid
		o.TotalPaisa = 12_350
	})

	res := client.ActingAs(&owner).Get("/staff/reports.csv?from=2026-12-09&to=2026-12-10").
		AssertOK().
		AssertHeaderContains("Content-Type", "text/csv").
		AssertDownload("chhapo-"+shop.Slug+"-2026-12-09-to-2026-12-10.csv").
		AssertHeaderContains("Content-Disposition", "attachment")

	lines := strings.Split(strings.TrimSpace(res.Body), "\n")
	want := []string{
		"date,orders,collected,cancelled,revenue_collected_npr,unpaid_outstanding_npr,expenses_npr,profit_npr",
		"2026-12-09,0,0,0,0.00,0.00,0.00,0.00",
		"2026-12-10,1,0,0,123.50,0.00,0.00,123.50",
		"total,1,0,0,123.50,0.00,0.00,123.50",
	}
	if len(lines) != len(want) {
		t.Fatalf("csv has %d lines, want %d:\n%s", len(lines), len(want), res.Body)
	}
	for i := range want {
		if strings.TrimRight(lines[i], "\r") != want[i] {
			t.Errorf("csv line %d = %q, want %q", i, lines[i], want[i])
		}
	}
}
