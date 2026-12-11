package reports

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// DefaultDays is how many days a report covers when no range is given.
const DefaultDays = 7

// Index shows the owner's sales report for a date range.
func Index(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	report, err := build(r, shop)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Staff/Reports", inertia.Props{
		"shop":   shop,
		"report": report,
	})
}

// Export downloads the same report as a CSV file, one row per day and a
// total row at the end. Amounts are in rupees.
func Export(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	report, err := build(r, shop)
	if err != nil {
		return web.Fail(err)
	}

	name := fmt.Sprintf("chhapo-%s-%s-to-%s.csv", shop.Slug, report.From, report.To)

	return web.StreamDownload(name, func(w io.Writer) error {
		return writeCSV(w, report)
	}).WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Cache-Control", "no-store")
}

func build(r *web.Request, shop models.Shop) (actions.Report, error) {
	query := r.URL.Query()
	span := actions.ParseDateRange(r, query.Get("from"), query.Get("to"), DefaultDays)

	return actions.BuildReport(r, shop.ID, span)
}

func writeCSV(w io.Writer, report actions.Report) error {
	out := csv.NewWriter(w)
	_ = out.Write([]string{"date", "orders", "collected", "cancelled", "revenue_collected_npr", "unpaid_outstanding_npr"})
	for _, day := range append(report.Days, report.Totals) {
		_ = out.Write([]string{
			day.Day,
			strconv.FormatInt(day.Orders, 10),
			strconv.FormatInt(day.Collected, 10),
			strconv.FormatInt(day.Cancelled, 10),
			rupees(day.RevenuePaisa),
			rupees(day.UnpaidPaisa),
		})
	}
	out.Flush()

	return out.Error()
}

// rupees writes paisa as rupees with two decimals, such as 1234.50.
func rupees(paisa int64) string {
	sign := ""
	if paisa < 0 {
		sign, paisa = "-", -paisa
	}

	return fmt.Sprintf("%s%d.%02d", sign, paisa/100, paisa%100)
}

// ownShop loads the signed-in owner's shop. Reports show takings, so only
// the shop's owner sees them.
func ownShop(r *web.Request) (models.Shop, error) {
	user := models.CurrentUser(r)
	if user.ShopID == nil {
		return models.Shop{}, &web.Error{Status: http.StatusForbidden, Message: "Your account isn't linked to a shop yet."}
	}

	shop, err := model.Find[models.Shop](r, *user.ShopID)
	if err != nil {
		return models.Shop{}, err
	}

	if err := auth.Authorize(r, viewReports(&shop)); err != nil {
		return models.Shop{}, err
	}

	return shop, nil
}

func viewReports(shop *models.Shop) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.WorksAt(shop.ID) && user.Role == models.Owner)
	}
}
