package feature_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
)

func expenseBody(day, category string, paisa int64, note any) map[string]any {
	return map[string]any{"spent_on": day, "category": category, "amount_paisa": paisa, "note": note}
}

func TestOnlyOwnersRecordExpenses(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)

	client.WithoutRedirects().Get("/staff/expenses").AssertRedirect("/login")
	client.ActingAs(&staff).Get("/staff/expenses").AssertForbidden()
	client.ActingAs(&staff).PostJSON("/staff/expenses", expenseBody("2026-12-10", "paper", 1000, nil)).AssertForbidden()
	client.AssertDatabaseCount("expenses", 0)
}

func TestTheOwnerRecordsAndDeletesExpenses(t *testing.T) {
	client := newClient(t)
	client.TravelTo(time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC))
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/staff/expenses", expenseBody("2026-12-10", "paper", 250_000, "  10 reams A4  ")).
		AssertValid()
	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/staff/expenses", expenseBody("2026-12-11", "toner", 120_000, "")).
		AssertValid()

	client.AssertDatabaseHas("expenses", db.Values{"shop_id": shop.ID, "user_id": owner.ID, "category": "paper", "amount_paisa": 250_000, "note": "10 reams A4"})
	client.AssertDatabaseHas("expenses", db.Values{"shop_id": shop.ID, "category": "toner", "note": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"shop_id": shop.ID, "action": "expense.created"})

	client.ActingAs(&owner).Get("/staff/expenses?from=2026-12-01&to=2026-12-11").AssertOK().
		AssertInertia("Staff/Expenses").
		AssertProp("total_paisa", 370_000).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("expenses.data", 2).
				Equals("expenses.data.0.category", "toner").
				Count("totals", 2).
				Count("categories", 7).
				Etc()
		})

	paper, err := model.Query[models.Expense]().WhereEq("category", "paper").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).WithoutRedirects().From("/staff/expenses").Delete("/staff/expenses/" + strconv.FormatInt(paper.ID, 10)).AssertRedirect("/staff/expenses")
	client.AssertDatabaseMissing("expenses", db.Values{"id": paper.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"shop_id": shop.ID, "action": "expense.deleted"})
}

func TestExpensesAreValidated(t *testing.T) {
	client := newClient(t)
	client.TravelTo(time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC))
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).PostJSON("/staff/expenses", expenseBody("2026-12-12", "paper", 100, nil)).
		AssertUnprocessable().AssertInvalid("spent_on")
	client.ActingAs(&owner).PostJSON("/staff/expenses", expenseBody("2015-01-01", "paper", 100, nil)).
		AssertUnprocessable().AssertInvalid("spent_on")
	client.ActingAs(&owner).PostJSON("/staff/expenses", expenseBody("not a date", "paper", 100, nil)).
		AssertUnprocessable().AssertInvalid("spent_on")
	client.ActingAs(&owner).PostJSON("/staff/expenses", expenseBody("2026-12-10", "snacks", 100, nil)).
		AssertUnprocessable().AssertInvalid("category")
	client.ActingAs(&owner).PostJSON("/staff/expenses", expenseBody("2026-12-10", "rent", 0, nil)).
		AssertUnprocessable().AssertInvalid("amount_paisa")
	client.ActingAs(&owner).PostJSON("/staff/expenses", expenseBody("2026-12-10", "rent", models.MaxExpensePaisa+1, nil)).
		AssertUnprocessable().AssertInvalid("amount_paisa")
	client.ActingAs(&owner).PostJSON("/staff/expenses", expenseBody("2026-12-10", "rent", 100, strings.Repeat("x", 256))).
		AssertUnprocessable().AssertInvalid("note")
	client.AssertDatabaseCount("expenses", 0)
}

func TestAShopSeesOnlyItsOwnExpenses(t *testing.T) {
	client := newClient(t)
	client.TravelTo(time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC))
	shop := openShop(t, client)
	other := openShop(t, client)
	owner := ownerOf(client, shop)
	otherOwner := ownerOf(client, other)

	client.ActingAs(&otherOwner).WithoutRedirects().
		PostJSON("/staff/expenses", expenseBody("2026-12-10", "rent", 500_000, nil)).AssertValid()
	theirs, err := model.Query[models.Expense]().WhereEq("shop_id", other.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/staff/expenses").AssertOK().AssertProp("total_paisa", 0)
	client.ActingAs(&owner).Delete("/staff/expenses/" + strconv.FormatInt(theirs.ID, 10)).AssertNotFound()
	client.AssertDatabaseHas("expenses", db.Values{"id": theirs.ID})
}

func TestReportsTakeExpensesOffWhatWasCollected(t *testing.T) {
	client := newClient(t)
	client.TravelTo(time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC))
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	reportOrder(t, client, shop, "PAID1", time.Date(2026, 12, 10, 6, 0, 0, 0, time.UTC), func(o *models.Order) {
		o.PaymentStatus = models.Paid
		o.TotalPaisa = 50_000
	})
	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/staff/expenses", expenseBody("2026-12-10", "electricity", 20_000, nil)).AssertValid()
	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/staff/expenses", expenseBody("2026-12-11", "salary", 80_000, nil)).AssertValid()

	client.ActingAs(&owner).Get("/staff/reports?from=2026-12-10&to=2026-12-11").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("report.totals.revenue_paisa", 50_000).
				Equals("report.totals.expenses_paisa", 100_000).
				Equals("report.totals.profit_paisa", -50_000).
				Equals("report.days.0.expenses_paisa", 20_000).
				Equals("report.days.0.profit_paisa", 30_000).
				Equals("report.days.1.profit_paisa", -80_000).
				Etc()
		})

	csv := string(client.ActingAs(&owner).Get("/staff/reports.csv?from=2026-12-10&to=2026-12-11").AssertOK().Body)
	for _, line := range []string{
		"2026-12-10,1,0,0,500.00,0.00,200.00,300.00",
		"2026-12-11,0,0,0,0.00,0.00,800.00,-800.00",
		"total,1,0,0,500.00,0.00,1000.00,-500.00",
	} {
		if !strings.Contains(csv, line) {
			t.Fatalf("CSV is missing %q:\n%s", line, csv)
		}
	}
}

func TestReportsShowBusyHoursAndPopularChoices(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	// 04:15 UTC is 10:00 in Nepal; 2026-12-10 is a Thursday there.
	placed := time.Date(2026, 12, 10, 4, 15, 0, 0, time.UTC)
	order := placeOrder(t, client, shop, pdfFile("notes.pdf", 3))
	updateOrder(t, client, order, db.Values{"created_at": placed, "updated_at": placed})
	reportOrder(t, client, shop, "CNCL2", placed, func(o *models.Order) { o.Status = models.Cancelled })

	client.ActingAs(&owner).Get("/staff/reports?from=2026-12-10&to=2026-12-10").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("report.insights.hours", 24).
				Count("report.insights.weekdays", 7).
				Equals("report.insights.hours.10", 2).
				Equals("report.insights.hours.9", 0).
				Equals("report.insights.weekdays.4", 2).
				Equals("report.insights.options.0.paper_size", "A4").
				Equals("report.insights.options.0.color_mode", "BW").
				Equals("report.insights.options.0.pages", 3).
				Equals("report.insights.online", 2).
				Equals("report.insights.counter", 0).
				Etc()
		})
}
