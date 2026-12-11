package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

// fakeKhalti answers Khalti's initiate and lookup calls the way the test
// sets them, and records what it was sent.
type fakeKhalti struct {
	mu             sync.Mutex
	initiateStatus int
	initiateBody   string
	lookupStatus   int
	lookupBody     string
	authorizations []string
	initiated      []map[string]any
	lookups        []map[string]any
}

func (f *fakeKhalti) set(change func(f *fakeKhalti)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f)
}

func (f *fakeKhalti) lookup(status int, body string) {
	f.set(func(f *fakeKhalti) { f.lookupStatus, f.lookupBody = status, body })
}

func khaltiClient(t *testing.T) (*laraveltest.Client, *fakeKhalti) {
	t.Helper()

	fake := &fakeKhalti{
		initiateStatus: http.StatusOK,
		initiateBody:   `{"pidx":"bZQLD9wRVWo4CdESSfuSsB","payment_url":"https://test-pay.khalti.com/?pidx=bZQLD9wRVWo4CdESSfuSsB","expires_at":"2026-12-11T18:00:00+05:45","expires_in":1800}`,
		lookupStatus:   http.StatusOK,
		lookupBody:     `{"pidx":"bZQLD9wRVWo4CdESSfuSsB","status":"Pending","total_amount":15000}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&body)

		fake.mu.Lock()
		fake.authorizations = append(fake.authorizations, r.Header.Get("Authorization"))
		status, answer := http.StatusNotFound, `{"detail":"Not found."}`
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/epayment/initiate/":
			fake.initiated = append(fake.initiated, body)
			status, answer = fake.initiateStatus, fake.initiateBody
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/epayment/lookup/":
			fake.lookups = append(fake.lookups, body)
			status, answer = fake.lookupStatus, fake.lookupBody
		}
		fake.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(server.Close)

	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"APP_URL":                 "https://print.example.com",
		"PAYMENTS_KHALTI_ENABLED": "true",
		"KHALTI_SECRET_KEY":       "test-key",
		"KHALTI_BASE_URL":         server.URL + "/api/v2/",
	}))

	return client, fake
}

// khaltiOrder places an order of Rs 150, over Khalti's Rs 10 minimum.
func khaltiOrder(t *testing.T, client *laraveltest.Client, shop models.Shop) models.Order {
	t.Helper()

	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	updateOrder(t, client, order, db.Values{"total_paisa": 15000})
	order.TotalPaisa = 15000

	return order
}

func startKhalti(t *testing.T, client *laraveltest.Client, order models.Order) models.Payment {
	t.Helper()

	client.WithoutRedirects().Post("/orders/"+order.ID.String()+"/payments/khalti", nil).
		AssertRedirect("https://test-pay.khalti.com/?pidx=bZQLD9wRVWo4CdESSfuSsB")

	return latestPayment(t, client, order)
}

func khaltiReturn(payment models.Payment) string {
	return "/payments/" + payment.ID.String() + "/khalti/return?pidx=bZQLD9wRVWo4CdESSfuSsB&status=Completed&amount=15000"
}

func TestCustomersPayWithKhalti(t *testing.T) {
	client, fake := khaltiClient(t)
	shop := openShop(t, client, func(s *models.Shop) { s.Name = "Patan Prints" })
	enableWallets(t, client, shop, false, true)
	order := khaltiOrder(t, client, shop)

	client.Get("/orders/"+order.ID.String()).AssertProp("payment.khalti", true).AssertProp("payment.esewa", false)

	payment := startKhalti(t, client, order)
	if payment.ProviderRef == nil || *payment.ProviderRef != "bZQLD9wRVWo4CdESSfuSsB" || payment.AmountPaisa != 15000 {
		t.Fatalf("payment = %+v", payment)
	}

	fake.mu.Lock()
	sent := fake.initiated[0]
	auth := fake.authorizations[0]
	fake.mu.Unlock()
	if auth != "Key test-key" {
		t.Errorf("Authorization = %q", auth)
	}
	if sent["amount"] != float64(15000) || sent["purchase_order_id"] != payment.Reference ||
		sent["return_url"] != "https://print.example.com/payments/"+payment.ID.String()+"/khalti/return" ||
		!strings.Contains(sent["purchase_order_name"].(string), order.Code) {
		t.Errorf("initiate body = %v", sent)
	}

	fake.lookup(http.StatusOK, `{"pidx":"bZQLD9wRVWo4CdESSfuSsB","total_amount":15000,"status":"Completed","transaction_id":"GFq9PFS7b2iYvL8Lir9oXe","fee":0,"refunded":false}`)
	client.Get(khaltiReturn(payment)).AssertFlash("payment", "paid")

	paid := reloadOrder(t, client, order)
	if paid.PaymentStatus != models.Paid || paid.PaymentMethod != models.MethodKhalti || paid.PaidAt == nil {
		t.Errorf("order: %s by %s", paid.PaymentStatus, paid.PaymentMethod)
	}
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "completed"})

	// Replaying the return changes nothing.
	client.Get(khaltiReturn(payment)).AssertFlash("payment", "already_done")
	client.AssertDatabaseCount("payments", 1)
}

func TestKhaltiOnlyCountsACompletedLookupForTheRightAmount(t *testing.T) {
	client, fake := khaltiClient(t)
	shop := openShop(t, client)
	enableWallets(t, client, shop, false, true)
	order := khaltiOrder(t, client, shop)
	payment := startKhalti(t, client, order)

	// The return address says Completed, but Khalti's lookup doesn't.
	fake.lookup(http.StatusOK, `{"pidx":"bZQLD9wRVWo4CdESSfuSsB","total_amount":15000,"status":"Pending"}`)
	client.Get(khaltiReturn(payment)).AssertFlash("payment", "pending")

	// Completed, but for less.
	fake.lookup(http.StatusOK, `{"pidx":"bZQLD9wRVWo4CdESSfuSsB","total_amount":1000,"status":"Completed"}`)
	client.Get(khaltiReturn(payment)).AssertFlash("payment", "mismatch")

	// A return for some other pidx is refused without asking Khalti.
	client.Get("/payments/"+payment.ID.String()+"/khalti/return?pidx=someoneelse").AssertFlash("payment", "mismatch")

	// Khalti is down.
	fake.lookup(http.StatusInternalServerError, `<html>oops</html>`)
	client.Get(khaltiReturn(payment)).AssertFlash("payment", "unconfirmed")

	if unpaid := reloadOrder(t, client, order); unpaid.PaymentStatus != models.Unpaid {
		t.Errorf("order is %s", unpaid.PaymentStatus)
	}
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "initiated"})

	// The customer cancelled at Khalti, which answers 400.
	fake.lookup(http.StatusBadRequest, `{"pidx":"bZQLD9wRVWo4CdESSfuSsB","total_amount":15000,"status":"User canceled"}`)
	client.Get(khaltiReturn(payment)).AssertFlash("payment", "failed")
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "failed"})
	if unpaid := reloadOrder(t, client, order); unpaid.PaymentStatus != models.Unpaid {
		t.Errorf("order is %s", unpaid.PaymentStatus)
	}
}

func TestKhaltiOutagesAndSmallOrdersArentStarted(t *testing.T) {
	client, fake := khaltiClient(t)
	shop := openShop(t, client)
	enableWallets(t, client, shop, false, true)

	// Under Rs 10.
	small := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	client.Get("/orders/"+small.ID.String()).AssertProp("payment.khalti", false)
	client.WithHeader("Accept", "application/json").Post("/orders/"+small.ID.String()+"/payments/khalti", nil).
		AssertUnprocessable().AssertInvalidMessage("payment", "Rs 10")

	// Khalti refuses or is down.
	order := khaltiOrder(t, client, shop)
	fake.set(func(f *fakeKhalti) { f.initiateStatus, f.initiateBody = http.StatusServiceUnavailable, `down` })
	client.WithHeader("Accept", "application/json").Post("/orders/"+order.ID.String()+"/payments/khalti", nil).
		AssertUnprocessable().AssertInvalidMessage("payment", "Khalti isn't answering")
	client.AssertDatabaseHas("payments", db.Values{"order_id": order.ID, "status": "failed"})

	// An answer that would send the customer somewhere odd is refused.
	fake.set(func(f *fakeKhalti) {
		f.initiateStatus, f.initiateBody = http.StatusOK, `{"pidx":"abc","payment_url":"javascript:alert(1)"}`
	})
	client.WithHeader("Accept", "application/json").Post("/orders/"+order.ID.String()+"/payments/khalti", nil).
		AssertUnprocessable().AssertInvalid("payment")

	if unpaid := reloadOrder(t, client, order); unpaid.PaymentStatus != models.Unpaid {
		t.Errorf("order is %s", unpaid.PaymentStatus)
	}
}

func TestCancelledOrdersCantBePaidOnline(t *testing.T) {
	client, _ := khaltiClient(t)
	shop := openShop(t, client)
	enableWallets(t, client, shop, false, true)
	order := khaltiOrder(t, client, shop)
	updateOrder(t, client, order, db.Values{"status": models.Cancelled})

	client.Get("/orders/"+order.ID.String()).AssertProp("payment.payable", false).AssertProp("payment.khalti", false)
	client.WithHeader("Accept", "application/json").Post("/orders/"+order.ID.String()+"/payments/khalti", nil).
		AssertUnprocessable().AssertInvalid("payment")
	client.AssertDatabaseCount("payments", 0)
}
