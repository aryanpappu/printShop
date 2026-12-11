package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/services"
	"app/tests"
)

// The eSewa tests use a made-up merchant and secret, never eSewa's own
// values, and a fake status API.
const (
	esewaTestProduct = "CHHAPOTEST"
	esewaTestSecret  = "not-a-real-secret"
)

type fakeProvider struct {
	mu       sync.Mutex
	status   int
	body     string
	requests []*http.Request
	bodies   []string
}

func (f *fakeProvider) answer(status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status, f.body = status, body
}

func (f *fakeProvider) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return len(f.requests)
}

func (f *fakeProvider) last() (*http.Request, string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.requests) == 0 {
		return nil, ""
	}

	return f.requests[len(f.requests)-1], f.bodies[len(f.bodies)-1]
}

func newFakeProvider(t *testing.T) (*fakeProvider, *httptest.Server) {
	t.Helper()

	fake := &fakeProvider{status: http.StatusOK, body: `{}`}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body strings.Builder
		if r.Body != nil {
			buf := make([]byte, 4096)
			for {
				n, err := r.Body.Read(buf)
				body.Write(buf[:n])
				if err != nil {
					break
				}
			}
		}
		fake.mu.Lock()
		fake.requests = append(fake.requests, r)
		fake.bodies = append(fake.bodies, body.String())
		status, answer := fake.status, fake.body
		fake.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(server.Close)

	return fake, server
}

func esewaClient(t *testing.T) (*laraveltest.Client, *fakeProvider) {
	t.Helper()

	fake, server := newFakeProvider(t)
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"PAYMENTS_ESEWA_ENABLED": "true",
		"ESEWA_PRODUCT_CODE":     esewaTestProduct,
		"ESEWA_SECRET_KEY":       esewaTestSecret,
		"ESEWA_FORM_URL":         "https://esewa.test/api/epay/main/v2/form",
		"ESEWA_STATUS_URL":       server.URL + "/api/epay/transaction/status/",
	}))

	return client, fake
}

func enableWallets(t *testing.T, client *laraveltest.Client, shop models.Shop, esewa, khalti bool) {
	t.Helper()

	if err := actions.SavePaymentSettings(client.Context(), shop.ID, db.Values{"esewa_enabled": esewa, "khalti_enabled": khalti}); err != nil {
		t.Fatalf("save payment settings: %v", err)
	}
}

func latestPayment(t *testing.T, client *laraveltest.Client, order models.Order) models.Payment {
	t.Helper()

	payment, err := model.Query[models.Payment]().WhereEq("order_id", order.ID).Latest("created_at").First(client.Context())
	if err != nil {
		t.Fatalf("load payment: %v", err)
	}

	return payment
}

// startEsewa presses "Pay with eSewa" and returns the payment attempt.
func startEsewa(t *testing.T, client *laraveltest.Client, order models.Order) models.Payment {
	t.Helper()

	client.WithoutRedirects().Post("/orders/"+order.ID.String()+"/payments/esewa", nil).AssertRedirectContains("/esewa")

	return latestPayment(t, client, order)
}

// esewaData builds the base64 answer eSewa adds to the success address,
// signed with secret.
func esewaData(secret string, fields [][2]string) string {
	names := []string{}
	parts := []string{}
	for _, f := range fields {
		names = append(names, f[0])
	}
	names = append(names, "signed_field_names")
	values := map[string]string{"signed_field_names": strings.Join(names, ",")}
	for _, f := range fields {
		values[f[0]] = f[1]
	}
	for _, name := range names {
		parts = append(parts, name+"="+values[name])
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strings.Join(parts, ",")))
	values["signature"] = base64.StdEncoding.EncodeToString(mac.Sum(nil))

	raw, _ := json.Marshal(values)

	return base64.StdEncoding.EncodeToString(raw)
}

func esewaSuccessPath(payment models.Payment, total string, secret string) string {
	data := esewaData(secret, [][2]string{
		{"transaction_code", "T" + payment.Reference[:8]},
		{"status", "COMPLETE"},
		{"total_amount", total},
		{"transaction_uuid", payment.Reference},
		{"product_code", esewaTestProduct},
	})

	return "/payments/" + payment.ID.String() + "/esewa/success?data=" + url.QueryEscape(data)
}

func esewaStatus(payment models.Payment, status, total string) string {
	return `{"product_code":"` + esewaTestProduct + `","transaction_uuid":"` + payment.Reference +
		`","total_amount":` + total + `,"status":"` + status + `","ref_id":"000AWEO"}`
}

func TestCustomersPayWithEsewa(t *testing.T) {
	client, fake := esewaClient(t)
	shop := openShop(t, client)
	enableWallets(t, client, shop, true, false)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.Get("/orders/"+order.ID.String()).AssertProp("payment.esewa", true).AssertProp("payment.khalti", false)

	payment := startEsewa(t, client, order)
	if payment.Provider != models.Esewa || payment.AmountPaisa != order.TotalPaisa || payment.Status != models.PaymentInitiated {
		t.Fatalf("payment = %+v", payment)
	}

	// The page that posts to eSewa carries a signed form and may only post
	// to eSewa.
	form := client.Get("/payments/"+payment.ID.String()+"/esewa").AssertOK().
		AssertHeaderContains("Content-Security-Policy", "form-action https://esewa.test").
		AssertSee(`action="https://esewa.test/api/epay/main/v2/form"`).
		AssertSee(`name="transaction_uuid" value="` + payment.Reference + `"`).
		AssertSee(`name="total_amount" value="2"`).
		AssertSee(`name="product_code" value="` + esewaTestProduct + `"`)
	signature := actions.EsewaSign(esewaTestSecret, "total_amount=2,transaction_uuid="+payment.Reference+",product_code="+esewaTestProduct)
	match := regexp.MustCompile(`name="signature" value="([^"]+)"`).FindStringSubmatch(form.Body)
	if match == nil || html.UnescapeString(match[1]) != signature {
		t.Errorf("form signature = %v, want %s", match, signature)
	}

	fake.answer(http.StatusOK, esewaStatus(payment, "COMPLETE", "2.0"))
	client.WithoutRedirects().Get(esewaSuccessPath(payment, "2.0", esewaTestSecret)).
		AssertRedirect("/orders/" + order.ID.String())

	request, _ := fake.last()
	if q := request.URL.Query(); q.Get("product_code") != esewaTestProduct || q.Get("transaction_uuid") != payment.Reference || q.Get("total_amount") != "2" {
		t.Errorf("status API asked with %v", q)
	}

	paid := reloadOrder(t, client, order)
	if paid.PaymentStatus != models.Paid || paid.PaymentMethod != models.MethodEsewa || paid.PaidAt == nil {
		t.Errorf("order: %s by %s", paid.PaymentStatus, paid.PaymentMethod)
	}
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "completed", "provider_ref": "T" + payment.Reference[:8]})

	// The same answer again changes nothing and isn't counted twice.
	client.Get(esewaSuccessPath(payment, "2.0", esewaTestSecret)).AssertFlash("payment", "already_done")
	client.AssertDatabaseCount("payments", 1)

	// A paid order can't start another payment.
	client.WithHeader("Accept", "application/json").Post("/orders/"+order.ID.String()+"/payments/esewa", nil).
		AssertUnprocessable().AssertInvalid("payment")
}

func TestEsewaAnswersWithTheWrongAmountOrSignatureAreRefused(t *testing.T) {
	client, fake := esewaClient(t)
	shop := openShop(t, client)
	enableWallets(t, client, shop, true, false)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	payment := startEsewa(t, client, order)

	// Signed with someone else's key.
	fake.answer(http.StatusOK, esewaStatus(payment, "COMPLETE", "2.0"))
	client.Get(esewaSuccessPath(payment, "2.0", "another-secret")).AssertFlash("payment", "mismatch")
	// Tampered: a valid signature over a smaller amount.
	client.Get(esewaSuccessPath(payment, "1.0", esewaTestSecret)).AssertFlash("payment", "mismatch")
	// Garbage.
	client.Get("/payments/"+payment.ID.String()+"/esewa/success?data=bm90IGpzb24=").AssertFlash("payment", "mismatch")
	if fake.calls() != 0 {
		t.Errorf("eSewa's status API was asked %d times for refused answers", fake.calls())
	}

	// A correctly signed answer, but eSewa's status API holds less money.
	fake.answer(http.StatusOK, esewaStatus(payment, "COMPLETE", "1.0"))
	client.Get(esewaSuccessPath(payment, "2.0", esewaTestSecret)).AssertFlash("payment", "mismatch")

	if unpaid := reloadOrder(t, client, order); unpaid.PaymentStatus != models.Unpaid {
		t.Errorf("order is %s", unpaid.PaymentStatus)
	}
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "initiated"})
}

func TestEsewaAnswersForAnotherPaymentAreRefused(t *testing.T) {
	client, fake := esewaClient(t)
	shop := openShop(t, client)
	enableWallets(t, client, shop, true, false)
	first := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	second := placeOrder(t, client, shop, pdfFile("b.pdf", 1))
	paidOne := startEsewa(t, client, first)
	other := startEsewa(t, client, second)

	// Replaying the first payment's signed answer on the second.
	fake.answer(http.StatusOK, esewaStatus(paidOne, "COMPLETE", "2.0"))
	data := strings.TrimPrefix(esewaSuccessPath(paidOne, "2.0", esewaTestSecret), "/payments/"+paidOne.ID.String())
	client.Get("/payments/"+other.ID.String()+data).AssertFlash("payment", "mismatch")

	if unpaid := reloadOrder(t, client, second); unpaid.PaymentStatus != models.Unpaid {
		t.Errorf("second order is %s", unpaid.PaymentStatus)
	}
}

func TestEsewaFailuresAndOutagesLeaveTheOrderUnpaid(t *testing.T) {
	client, fake := esewaClient(t)
	shop := openShop(t, client)
	enableWallets(t, client, shop, true, false)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	payment := startEsewa(t, client, order)

	// eSewa is down: nothing is decided and the customer can check later.
	fake.answer(http.StatusServiceUnavailable, `<html>down</html>`)
	client.Get(esewaSuccessPath(payment, "2.0", esewaTestSecret)).AssertFlash("payment", "unconfirmed")
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "initiated"})
	client.Get("/orders/"+order.ID.String()).AssertProp("payment.checking", true)

	// Still pending at eSewa.
	fake.answer(http.StatusOK, esewaStatus(payment, "PENDING", "2.0"))
	client.Post("/orders/"+order.ID.String()+"/payments/check", nil).AssertFlash("payment", "pending")

	// eSewa never got it.
	fake.answer(http.StatusOK, `{"status":"NOT_FOUND"}`)
	client.Get("/payments/"+payment.ID.String()+"/esewa/failure").AssertFlash("payment", "failed")
	client.AssertDatabaseHas("payments", db.Values{"id": payment.ID, "status": "failed"})

	// A later COMPLETE for a failed attempt still settles it, because eSewa
	// holds the money.
	fake.answer(http.StatusOK, esewaStatus(payment, "COMPLETE", "2.0"))
	client.Get(esewaSuccessPath(payment, "2.0", esewaTestSecret)).AssertFlash("payment", "paid")

	if paid := reloadOrder(t, client, order); paid.PaymentStatus != models.Paid {
		t.Errorf("order is %s", paid.PaymentStatus)
	}
}

func TestASecondWalletPaymentForAPaidOrderIsKeptForARefund(t *testing.T) {
	client, fake := esewaClient(t)
	shop := openShop(t, client)
	enableWallets(t, client, shop, true, false)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	first := startEsewa(t, client, order)
	second := startEsewa(t, client, order)

	fake.answer(http.StatusOK, esewaStatus(first, "COMPLETE", "2.0"))
	client.Get(esewaSuccessPath(first, "2.0", esewaTestSecret)).AssertFlash("payment", "paid")
	fake.answer(http.StatusOK, esewaStatus(second, "COMPLETE", "2.0"))
	client.Get(esewaSuccessPath(second, "2.0", esewaTestSecret)).AssertFlash("payment", "duplicate")

	client.AssertDatabaseHas("payments", db.Values{"id": second.ID, "status": "duplicate"})
	client.AssertDatabaseCount("payments", 2)
	var completed int64
	completed, _ = db.SelectOne[int64](client.Context(), "select count(*) from payments where order_id = ? and status = 'completed'", order.ID)
	if completed != 1 {
		t.Errorf("%d completed payments for one order", completed)
	}
}

func TestWalletButtonsStayHiddenUntilSetUp(t *testing.T) {
	// No keys: the shop's switch alone shows nothing.
	client := newClient(t)
	shop := openShop(t, client)
	enableWallets(t, client, shop, true, true)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.Get("/orders/"+order.ID.String()).AssertProp("payment.esewa", false).AssertProp("payment.khalti", false)
	client.WithHeader("Accept", "application/json").Post("/orders/"+order.ID.String()+"/payments/esewa", nil).
		AssertUnprocessable().AssertInvalid("payment")

	// Keys set, but the shop has it switched off.
	keyed, _ := esewaClient(t)
	other := openShop(t, keyed)
	otherOrder := placeOrder(t, keyed, other, pdfFile("a.pdf", 1))
	keyed.Get("/orders/"+otherOrder.ID.String()).AssertProp("payment.esewa", false)

	// Orders taken at the counter aren't paid online.
	enableWallets(t, keyed, other, true, false)
	updateOrder(t, keyed, otherOrder, db.Values{"source": "counter"})
	keyed.Get("/orders/"+otherOrder.ID.String()).AssertProp("payment.esewa", false).AssertProp("payment.payable", false)
}

func TestSandboxWalletsAreRefusedInProduction(t *testing.T) {
	sandbox := services.Payments{
		Production: true,
		Esewa:      services.Esewa{Enabled: true, ProductCode: services.EsewaTestProductCode, SecretKey: "x", FormURL: "https://epay.esewa.com.np/api/epay/main/v2/form", StatusURL: "https://epay.esewa.com.np/api/epay/transaction/status/"},
		Khalti:     services.Khalti{Enabled: true, SecretKey: "x", BaseURL: "https://dev.khalti.com/api/v2/"},
	}
	if err := actions.CheckLiveSetup(sandbox, models.Esewa); err == nil {
		t.Error("eSewa's test merchant was accepted in production")
	}
	if err := actions.CheckLiveSetup(sandbox, models.Khalti); err == nil {
		t.Error("Khalti's sandbox was accepted in production")
	}

	live := sandbox
	live.Esewa.ProductCode = "LIVESHOP"
	live.Khalti.BaseURL = "https://khalti.com/api/v2/"
	if err := actions.CheckLiveSetup(live, models.Esewa); err != nil {
		t.Errorf("live eSewa refused: %v", err)
	}
	if err := actions.CheckLiveSetup(live, models.Khalti); err != nil {
		t.Errorf("live Khalti refused: %v", err)
	}

	live.Esewa.FormURL = "https://rc-epay.esewa.com.np/api/epay/main/v2/form"
	if err := actions.CheckLiveSetup(live, models.Esewa); err == nil {
		t.Error("eSewa's sandbox address was accepted in production")
	}

	sandbox.Production = false
	if err := actions.CheckLiveSetup(sandbox, models.Esewa); err != nil {
		t.Errorf("sandbox refused outside production: %v", err)
	}
}

func TestAProductionAppWithSandboxKeysShowsNoWalletButtons(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"APP_ENV":                "production",
		"APP_URL":                "http://example.com",
		"PAYMENTS_ESEWA_ENABLED": "true",
		"ESEWA_PRODUCT_CODE":     "EPAYTEST",
		"ESEWA_SECRET_KEY":       "sandbox",
	}))
	shop := openShop(t, client)
	enableWallets(t, client, shop, true, false)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.Get("/orders/"+order.ID.String()).AssertProp("payment.esewa", false)
	client.WithHeader("Accept", "application/json").Post("/orders/"+order.ID.String()+"/payments/esewa", nil).
		AssertUnprocessable().AssertInvalid("payment")
	client.AssertDatabaseCount("payments", 0)
}
