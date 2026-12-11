package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/webtest"

	"app/models"
)

func TestGuestsCantSeeOrderHistory(t *testing.T) {
	client := newClient(t)

	client.WithoutRedirects().Get("/staff/orders").AssertRedirect("/login")
}

func TestStaffSeeTheirShopsOrdersNewestFirst(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	user := staffOf(client, shop)

	older := reportOrder(t, client, shop, "OLDER", time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC), nil)
	newer := reportOrder(t, client, shop, "NEWER", time.Date(2026, 12, 5, 6, 0, 0, 0, time.UTC), nil)
	reportOrder(t, client, other, "THEIR", time.Date(2026, 12, 6, 6, 0, 0, 0, time.UTC), nil)

	client.ActingAs(&user).Get("/staff/orders").
		AssertOK().
		AssertInertia("Staff/Orders/Index").
		AssertProp("shop.id", shop.ID).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("orders.total", 2).
				Count("orders.data", 2).
				Equals("orders.data.0.id", newer.ID.String()).
				Equals("orders.data.1.id", older.ID.String())
		})
}

func TestOrderHistoryIsPaginated(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	start := time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC)
	for i := range 30 {
		reportOrder(t, client, shop, fmt.Sprintf("P%04d", i), start.Add(time.Duration(i)*time.Hour), nil)
	}

	client.ActingAs(&user).Get("/staff/orders?status=PENDING&page=2").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("orders.total", 30).
				Equals("orders.current_page", 2).
				Equals("orders.last_page", 2).
				Count("orders.data", 5).
				Equals("orders.data.0.code", "P0004").
				Where("orders.prev_page_url", func(prev string) bool {
					return strings.Contains(prev, "status=PENDING") && strings.Contains(prev, "page=1")
				})
		})
}

func TestStaffCanSearchOrdersByCodeNameOrPhone(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	placed := time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC)

	sita := reportOrder(t, client, shop, "SITA2", placed, func(o *models.Order) {
		o.CustomerName = "Sita Sharma"
		o.CustomerPhone = "980-000-1234"
	})
	ram := reportOrder(t, client, shop, "RAM34", placed, func(o *models.Order) {
		o.CustomerName = "Ram Thapa"
		o.CustomerPhone = "9811111111"
	})
	reportOrder(t, client, shop, "50OFF", placed, func(o *models.Order) {
		o.CustomerName = "Hari"
	})

	search := func(q string, want ...models.Order) {
		t.Helper()
		client.ActingAs(&user).Get("/staff/orders?q="+url.QueryEscape(q)).
			AssertOK().
			AssertProp("filters.q", q).
			AssertInertiaMatches(func(props *webtest.JSON) {
				props.Count("orders.data", len(want))
				for i, order := range want {
					props.Equals(fmt.Sprintf("orders.data.%d.id", i), order.ID.String())
				}
			})
	}

	search("sita2", sita)
	search("thapa", ram)
	search("98111", ram)
	search("9800001234", sita)
	search("%") // a literal %, which must not match everything
}

func TestStaffCanFilterOrdersByStatusAndDay(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	// 18:30 UTC on the 9th is already the 10th in Nepal.
	tenth := reportOrder(t, client, shop, "TENTH", time.Date(2026, 12, 9, 18, 30, 0, 0, time.UTC), func(o *models.Order) {
		o.Status = models.Ready
	})
	reportOrder(t, client, shop, "NINTH", time.Date(2026, 12, 9, 18, 0, 0, 0, time.UTC), func(o *models.Order) {
		o.Status = models.Ready
	})
	reportOrder(t, client, shop, "DONE1", time.Date(2026, 12, 10, 6, 0, 0, 0, time.UTC), func(o *models.Order) {
		o.Status = models.Collected
	})

	client.ActingAs(&user).Get("/staff/orders?status=READY&from=2026-12-10&to=2026-12-10").
		AssertOK().
		AssertProp("filters.status", "READY").
		AssertProp("filters.from", "2026-12-10").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("orders.data", 1).Equals("orders.data.0.id", tenth.ID.String())
		})

	// Unknown filters are ignored rather than breaking the page.
	client.ActingAs(&user).Get("/staff/orders?status=LOST&from=yesterday").
		AssertOK().
		AssertProp("filters.status", "").
		AssertProp("filters.from", "").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("orders.data", 3)
		})
}

func TestStaffCanOpenAnOrdersDetail(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("thesis.pdf", 2))

	client.ActingAs(&user).Get("/staff/orders/"+order.ID.String()).
		AssertOK().
		AssertInertia("Staff/Orders/Show").
		AssertProp("order.id", order.ID.String()).
		AssertProp("order.code", order.Code).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("order.items", 1).
				Equals("order.items.0.upload.original_name", "thesis.pdf").
				Equals("order.items.0.page_count", 2)
		})

	client.ActingAs(&user).Get("/staff/orders/" + order.ID.String() + "/files/" + fmt.Sprint(order.Items[0].ID)).
		AssertOK().
		AssertDownload("thesis.pdf")
}

func TestStaffCantOpenAnotherShopsOrder(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	user := staffOf(client, shop)
	theirs := placeOrder(t, client, other, pdfFile("a.pdf", 1))

	client.ActingAs(&user).Get("/staff/orders/" + theirs.ID.String()).AssertNotFound()
}

func TestStatusChangesFromTheDetailPageGoBackToIt(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	page := "/staff/orders/" + order.ID.String()

	client.ActingAs(&user).WithoutRedirects().From(page).
		PatchJSON(page, map[string]any{"status": "PRINTING", "payment_status": "PAID"}).
		AssertRedirect(page)

	client.ActingAs(&user).Get(page).
		AssertOK().
		AssertProp("order.status", "PRINTING").
		AssertProp("order.payment_status", "PAID")
}
