package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
)

// qrImage is a small valid PNG, as an owner's Fonepay QR screenshot.
func qrImage() webtest.File {
	return webtest.FakeImage("qr", "fonepay.png", 300, 300)
}

func reloadOrder(t *testing.T, client *laraveltest.Client, order models.Order) models.Order {
	t.Helper()

	fresh, err := model.Find[models.Order](client.Context(), order.ID)
	if err != nil {
		t.Fatalf("reload order: %v", err)
	}

	return fresh
}

func uploadShopQR(t *testing.T, client *laraveltest.Client, shop models.Shop) {
	t.Helper()

	owner := ownerOf(client, shop)
	client.ActingAs(&owner).WithoutRedirects().From("/staff/settings").
		Upload("/staff/settings/payment-qr", nil, qrImage()).AssertRedirect("/staff/settings")
}

// N3: the owner uploads the shop's own Fonepay QR; it's kept privately and
// shown to customers whose order is still to be paid.
func TestOwnersUploadTheShopsPaymentQR(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).WithoutRedirects().From("/staff/settings").
		Upload("/staff/settings/payment-qr", nil, qrImage()).AssertRedirect("/staff/settings")

	settings, err := actions.PaymentSettings(client.Context(), shop.ID)
	if err != nil || !settings.HasQR() || !strings.HasPrefix(*settings.QRPath, "shop-qr/") {
		t.Fatalf("settings = %+v, %v", settings, err)
	}

	client.ActingAs(&owner).Get("/staff/settings").AssertOK().
		AssertProp("payment_settings.has_qr", true).
		AssertProp("payment_settings.qr_url", "http://example.com/staff/settings/payment-qr")
	client.ActingAs(&owner).Get("/staff/settings/payment-qr").AssertOK().AssertHeader("Content-Type", "image/png")
	client.Get("/staff/settings/payment-qr").AssertRedirectContains("/login")

	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	client.Get("/orders/"+order.ID.String()).AssertOK().
		AssertProp("payment.payable", true).
		AssertProp("payment.qr", true).
		AssertProp("payment.qr_url", "http://example.com/orders/"+order.ID.String()+"/payment-qr")
	client.Get("/orders/"+order.ID.String()+"/payment-qr").AssertOK().AssertHeader("Cache-Control", "private, no-store")

	// Once paid, the QR isn't offered or served any more.
	updateOrder(t, client, order, db.Values{"payment_status": models.Paid})
	client.Get("/orders/" + order.ID.String() + "/payment-qr").AssertNotFound()
	client.Get("/orders/"+order.ID.String()).AssertProp("payment.qr", false)

	// Removing it stops showing it.
	client.ActingAs(&owner).WithoutRedirects().From("/staff/settings").
		Delete("/staff/settings/payment-qr").AssertRedirect("/staff/settings")
	client.ActingAs(&owner).Get("/staff/settings/payment-qr").AssertNotFound()
	if settings, _ := actions.PaymentSettings(client.Context(), shop.ID); settings.HasQR() {
		t.Error("the QR is still saved after removing it")
	}
}

func TestOnlyOwnersChangePaymentSettingsAndOnlyImagesAreKept(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	owner := ownerOf(client, shop)

	client.ActingAs(&staff).Upload("/staff/settings/payment-qr", nil, qrImage()).AssertForbidden()
	client.ActingAs(&staff).PutJSON("/staff/settings/payments", map[string]any{"esewa_enabled": true}).AssertForbidden()
	client.ActingAs(&staff).PutJSON("/staff/settings/receipts", map[string]any{"pan_number": "123456789"}).AssertForbidden()

	fake := webtest.File{Field: "qr", Name: "qr.png", Content: []byte("not really a picture")}
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Upload("/staff/settings/payment-qr", nil, fake).AssertUnprocessable().AssertInvalid("qr")
	tiny := webtest.FakeImage("qr", "qr.png", 10, 10)
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		Upload("/staff/settings/payment-qr", nil, tiny).AssertUnprocessable().AssertInvalid("qr")

	client.AssertDatabaseCount("shop_payment_settings", 0)
}

// N3: "I've paid" records the customer's word, once, and never marks the
// order paid by itself.
func TestCustomersSayTheyPaidByQRAndStaffMarkItPaid(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	uploadShopQR(t, client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	path := "/orders/" + order.ID.String() + "/payment-claim"

	client.WithoutRedirects().Post(path, nil).AssertRedirect("/orders/" + order.ID.String())
	claimed := reloadOrder(t, client, order)
	if claimed.PaymentClaimedAt == nil || claimed.PaymentStatus != models.Unpaid {
		t.Fatalf("after the claim: claimed %v, payment %s", claimed.PaymentClaimedAt, claimed.PaymentStatus)
	}

	// A second tap changes nothing.
	client.Travel(time.Minute)
	client.WithoutRedirects().Post(path, nil).AssertRedirect("/orders/" + order.ID.String())
	again := reloadOrder(t, client, order)
	if !again.PaymentClaimedAt.Equal(*claimed.PaymentClaimedAt) {
		t.Errorf("the second tap moved the claim from %v to %v", claimed.PaymentClaimedAt, again.PaymentClaimedAt)
	}

	staff := staffOf(client, shop)
	page := client.ActingAs(&staff).Get(orderPath(order)).AssertOK()
	if page.Prop[*string]("order.payment_claimed_at") == nil {
		t.Error("staff don't see that the customer says they paid")
	}

	client.ActingAs(&staff).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"payment_status": "PAID"}).AssertValid()
	paid := reloadOrder(t, client, order)
	if paid.PaymentStatus != models.Paid || paid.PaymentMethod != models.MethodFonepay || paid.PaidAt == nil {
		t.Errorf("marked paid: %s by %s at %v", paid.PaymentStatus, paid.PaymentMethod, paid.PaidAt)
	}

	// A paid order can't be claimed again.
	client.WithHeader("Accept", "application/json").Post(path, nil).AssertUnprocessable().AssertInvalid("payment")
}

func TestClaimsNeedAShopQRAndAreRateLimited(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	path := "/orders/" + order.ID.String() + "/payment-claim"

	client.WithHeader("Accept", "application/json").Post(path, nil).AssertUnprocessable().AssertInvalid("payment")

	uploadShopQR(t, client, shop)
	for range 10 {
		client.WithoutRedirects().Post(path, nil).AssertFound()
	}
	client.WithHeader("Accept", "application/json").Post(path, nil).
		AssertUnprocessable().AssertInvalidMessage("payment", "Too many tries")
}

func TestStaffPickHowAnOrderWasPaid(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&staff).WithoutRedirects().
		PatchJSON(orderPath(order), map[string]any{"payment_status": "PAID", "payment_method": "BANK"}).AssertValid()
	if paid := reloadOrder(t, client, order); paid.PaymentMethod != models.MethodBank || paid.PaidAt == nil {
		t.Errorf("paid by %s at %v", paid.PaymentMethod, paid.PaidAt)
	}

	client.ActingAs(&staff).WithoutRedirects().
		PatchJSON(orderPath(order), map[string]any{"payment_status": "PAID", "payment_method": "ESEWA"}).AssertInvalid("payment_method")

	client.ActingAs(&staff).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"payment_status": "UNPAID"}).AssertValid()
	if unpaid := reloadOrder(t, client, order); unpaid.PaidAt != nil || unpaid.PaymentMethod != models.MethodCounter {
		t.Errorf("unpaid: method %s, paid at %v", unpaid.PaymentMethod, unpaid.PaidAt)
	}

	// Cash is the default.
	client.ActingAs(&staff).WithoutRedirects().PatchJSON(orderPath(order), map[string]any{"payment_status": "PAID"}).AssertValid()
	if paid := reloadOrder(t, client, order); paid.PaymentMethod != models.MethodCash {
		t.Errorf("default method %s", paid.PaymentMethod)
	}
}

func TestOrdersPaidOnlineCantBeUnmarkedAtTheCounter(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	updateOrder(t, client, order, db.Values{"payment_status": models.Paid, "payment_method": models.MethodEsewa})

	client.ActingAs(&staff).WithoutRedirects().
		PatchJSON(orderPath(order), map[string]any{"payment_status": "UNPAID"}).
		AssertInvalidMessage("payment_status", "paid online")
}
