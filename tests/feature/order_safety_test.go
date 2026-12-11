package feature_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notificationtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/handlers/queue"
	"app/listeners"
	"app/models"
	"app/notifications"
	"app/tests"
)

func orderPath(order models.Order) string {
	return "/staff/orders/" + order.ID.String()
}

// B2: a status change is checked against the order as it is now, so a
// second click (or a second staff member) can't repeat a move that already
// happened.
func TestAStatusChangeIsCheckedAgainstTheCurrentOrder(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	sent := notificationtest.New(client)

	client.ActingAs(&user).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"status": "READY"}).AssertValid()
	client.ActingAs(&user).PatchJSON(orderPath(order), map[string]any{"status": "READY"}).
		AssertUnprocessable().AssertInvalidMessage("status", "reload")
	client.ActingAs(&user).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"status": "COLLECTED"}).AssertValid()
	client.ActingAs(&user).PatchJSON(orderPath(order), map[string]any{"status": "CANCELLED"}).
		AssertUnprocessable().AssertInvalid("status")

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "COLLECTED"})
	sent.AssertSentTimes[notifications.OrderReady](1)
}

// B3: an order that goes back from Ready and then to Ready again isn't
// texted twice.
func TestTheReadyTextIsSentOnce(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	sent := notificationtest.New(client)

	for _, status := range []string{"READY", "PRINTING", "READY"} {
		client.ActingAs(&user).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"status": status}).AssertValid()
	}

	sent.AssertSentTimes[notifications.OrderReady](1)
	client.AssertDatabaseMissing("orders", db.Values{"id": order.ID, "ready_notified_at": nil})
}

// T4: two listeners racing for the same move (two requests that both saw
// the order before Ready) send one text, because the first one claims it.
func TestTwoReadyEventsForOneOrderSendOneText(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	sent := notificationtest.New(client)
	changed := events.OrderStatusChanged{
		OrderID: order.ID, ShopID: shop.ID, Code: order.Code, CustomerPhone: "9800000000",
		From: models.Printing, To: models.Ready,
	}

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for range 2 {
		wg.Go(func() { errs <- listeners.NotifyCustomerWhenReady(db.Concurrent(client.Context()), changed) })
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	sent.AssertSentTimes[notifications.OrderReady](1)
}

// S11: texts go only to Nepali numbers unless the shop allows others.
func TestInternationalNumbersArentTextedUnlessAllowed(t *testing.T) {
	for allowed, want := range map[string]int{"false": 0, "true": 1} {
		t.Run("allowed="+allowed, func(t *testing.T) {
			client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"SMS_ALLOW_INTERNATIONAL": allowed}))
			shop := openShop(t, client)
			user := staffOf(client, shop)
			order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
			updateOrder(t, client, order, db.Values{"customer_phone": "+1 555 555 0123"})
			sent := notificationtest.New(client)

			client.ActingAs(&user).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"status": "READY"}).AssertValid()

			client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "READY"})
			sent.AssertSentTimes[notifications.OrderReady](want)
		})
	}
}

// N11: SMS_SENDER=sparrow sends the ready text through Sparrow SMS.
func TestTheReadyTextCanGoThroughSparrow(t *testing.T) {
	var mu sync.Mutex
	received := []url.Values{}
	sparrow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		received = append(received, r.PostForm)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":1,"response_code":200,"response":"1 messages has been queued for delivery"}`))
	}))
	t.Cleanup(sparrow.Close)

	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"SMS_SENDER":    "sparrow",
		"SPARROW_TOKEN": "test-token",
		"SPARROW_FROM":  "TheAlert",
		"SPARROW_URL":   sparrow.URL + "/v2/sms/",
	}))
	shop := openShop(t, client, func(s *models.Shop) { s.Name = "Patan Prints" })
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&user).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"status": "READY"}).AssertValid()

	mu.Lock()
	defer mu.Unlock()
	if len(received) != 1 {
		t.Fatalf("Sparrow got %d requests, want 1", len(received))
	}
	form := received[0]
	want := url.Values{
		"token": {"test-token"},
		"from":  {"TheAlert"},
		"to":    {"9800000000"},
		"text":  {"Chhapo: your order " + order.Code + " at Patan Prints is ready to collect."},
	}
	for key, value := range want {
		if form.Get(key) != value[0] {
			t.Errorf("Sparrow got %s=%q, want %q", key, form.Get(key), value[0])
		}
	}
}

func TestSparrowsRefusalsArentRetriedAndNeverUndoTheStatus(t *testing.T) {
	calls := 0
	var mu sync.Mutex
	sparrow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"response_code":1002,"response":"Invalid Token"}`))
	}))
	t.Cleanup(sparrow.Close)

	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"SMS_SENDER":    "sparrow",
		"SPARROW_TOKEN": "wrong",
		"SPARROW_FROM":  "TheAlert",
		"SPARROW_URL":   sparrow.URL,
	}))
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&user).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"status": "READY"}).AssertValid()

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "READY"})
	mu.Lock()
	defer mu.Unlock()
	if calls != 1 {
		t.Errorf("Sparrow was called %d times, want 1 (a refusal isn't retried)", calls)
	}
}

func TestSparrowRoutesAndNumbers(t *testing.T) {
	if got := notifications.SMSRoutes("sparrow", "+9779800000000"); got["sparrow"] != "+9779800000000" || len(got) != 1 {
		t.Errorf("sparrow routes = %v", got)
	}
	if got := notifications.SMSRoutes("telnyx", "+9779800000000"); got["sms"] != "+9779800000000" || len(got) != 1 {
		t.Errorf("telnyx routes = %v", got)
	}
	if !notifications.IsNepaliNumber("+9779800000000") || notifications.IsNepaliNumber("+15555550123") {
		t.Error("IsNepaliNumber is wrong")
	}
	if err := (notifications.SparrowText{Body: " "}).Validate(); err == nil {
		t.Error("an empty Sparrow text was accepted")
	}
}

// B6: a cancelled order's payment is frozen, and revenue leaves cancelled
// orders out even when they were marked paid.
func TestACancelledOrdersPaymentCantChange(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&user).PatchJSON(orderPath(order), map[string]any{"status": "CANCELLED", "payment_status": "PAID"}).
		AssertUnprocessable().AssertInvalid("payment_status")
	client.ActingAs(&user).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"status": "CANCELLED"}).AssertValid()
	client.ActingAs(&user).PatchJSON(orderPath(order), map[string]any{"payment_status": "PAID"}).
		AssertUnprocessable().AssertInvalidMessage("payment_status", "A cancelled order's payment can't be changed.")

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "CANCELLED", "payment_status": "UNPAID"})
}

func TestRevenueLeavesOutCancelledOrders(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	day := time.Date(2026, 12, 10, 6, 0, 0, 0, time.UTC)
	reportOrder(t, client, shop, "PAID1", day, func(o *models.Order) {
		o.Status, o.PaymentStatus, o.TotalPaisa = models.Collected, models.Paid, 5_000
	})
	reportOrder(t, client, shop, "REFND", day, func(o *models.Order) {
		o.Status, o.PaymentStatus, o.TotalPaisa = models.Cancelled, models.Paid, 7_000
	})

	client.ActingAs(&owner).Get("/staff/reports?from=2026-12-10&to=2026-12-10").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("report.totals.revenue_paisa", 5_000).Equals("report.totals.cancelled", 1)
		})
}

// B4: saving prices twice in a row (as a double submit does) leaves one
// clean price list, never duplicates or an error.
func TestSavingPricesTwiceLeavesOnePriceList(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	for range 2 {
		client.ActingAs(&owner).WithoutRedirects().PutJSON("/staff/settings", settingsBody()).AssertValid()
	}

	client.AssertDatabaseCount("price_rules", 2)
	client.AssertDatabaseCount("binding_prices", 1)
}

// B5, T6: prices have an upper limit, so totals can't overflow.
func TestPricesHaveAnUpperLimit(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	body := settingsBody()
	body["bindings"] = []map[string]any{{"binding": "STAPLE", "price": 1_000_001}}
	client.ActingAs(&owner).PutJSON("/staff/settings", body).AssertUnprocessable().AssertInvalidMessage("bindings", "Rs 10,000")

	body = settingsBody()
	body["bindings"] = []map[string]any{{"binding": "STAPLE", "price": 1_000_000}}
	client.ActingAs(&owner).WithoutRedirects().PutJSON("/staff/settings", body).AssertValid()

	// The database refuses what the form would, too.
	if _, err := db.Table("binding_prices").WhereEq("shop_id", shop.ID).Update(client.Context(), db.Values{"price": 1_000_001}); err == nil {
		t.Error("the database took a binding price over Rs 10,000")
	}
	if err := db.Table("orders").Insert(client.Context(), db.Values{"id": "01a26600-0000-7000-8000-000000000001", "shop_id": shop.ID, "code": "NEGTV", "customer_name": "X", "paper_size": "A4", "mode": "PER_FILE", "total_paisa": -1}); err == nil {
		t.Error("the database took a negative order total")
	}
}

// S7: downloads get a clean name made from the original and the real type.
func TestDownloadNamesAreCleaned(t *testing.T) {
	cases := []struct {
		name, contentType, want string
	}{
		{"thesis.pdf", "application/pdf", "thesis.pdf"},
		{"photo.JPEG", "image/jpeg", "photo.jpg"},
		{`a"b<c>d|e?.pdf`, "application/pdf", "a_b_c_d_e_.pdf"},
		{"not-really.pdf", "image/png", "not-really.png"},
		{"...", "application/pdf", "file.pdf"},
		{"weird", "application/octet-stream", "weird.bin"},
	}
	for _, c := range cases {
		got := models.Upload{OriginalName: c.name, ContentType: c.contentType}.DownloadName()
		if got != c.want {
			t.Errorf("DownloadName(%q, %s) = %q, want %q", c.name, c.contentType, got, c.want)
		}
	}
}

func TestDownloadsUseTheCleanName(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile(`my "final" thesis.pdf`, 1))

	client.ActingAs(&user).
		Get(orderPath(order) + "/files/" + strconv.FormatInt(order.Items[0].ID, 10)).
		AssertOK().
		AssertDownload("my _final_ thesis.pdf")
}

// S10: the queue says how many open orders there are when it shows only
// the oldest ones.
func TestTheQueueCountsTheOrdersItCantShow(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	for i := range queue.MaxOpenOrders + 5 {
		reportOrder(t, client, shop, "Q"+strconv.Itoa(10_000 + i)[1:], time.Now().Add(-time.Duration(i)*time.Minute), nil)
	}

	client.ActingAs(&user).Get("/staff").AssertOK().
		AssertProp("open_total", queue.MaxOpenOrders+5).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("open", queue.MaxOpenOrders)
		})
}

// C1: staff pages answer 403 for an account that isn't linked to a shop.
func TestStaffPagesNeedAShop(t *testing.T) {
	client := newClient(t)
	admin := platformAdmin(client)
	user := client.Create(factories.User)

	for _, path := range []string{"/staff/settings", "/staff/reports", "/staff/team", "/staff/orders"} {
		client.ActingAs(&user).Get(path).AssertForbidden()
	}
	client.ActingAs(&admin).Get("/staff/settings").AssertForbidden()
}
