package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"
	"go.laravel.com/sms"
	"go.laravel.com/smstest"

	"app/events"
	"app/listeners"
	"app/models"
	"app/notifications"
	"app/tests"
)

func TestCustomersAreTextedWhenTheirOrderIsReady(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client, func(s *models.Shop) { s.Name = "Bhaktapur Prints" })
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	updateOrder(t, client, order, db.Values{"status": models.Printing})
	sent := notificationtest.New(client)

	client.ActingAs(&user).WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "READY"}).
		AssertValid()

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "READY"})
	sent.AssertSentTimes[notifications.OrderReady](1)
	sent.AssertSentTo(notification.Routes{"sms": "+9779800000000"}, func(ready notificationtest.Sent[notifications.OrderReady]) bool {
		text, ok := ready.Message[sms.Text]()

		return ok && ready.Queued &&
			text.Body == "Chhapo: your order "+order.Code+" at Bhaktapur Prints is ready to collect."
	})
}

func TestTheReadyTextGoesOutThroughTheQueue(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	texts := smstest.New(client)

	// The test queue runs jobs straight away, so the text is sent by the time
	// the request returns.
	client.ActingAs(&user).WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "READY"}).
		AssertValid()

	texts.AssertSentTimes(1)
	texts.AssertSent(func(message sms.Message) bool {
		return message.To == "+9779800000000" && message.Text == "Chhapo: your order "+order.Code+" at "+shop.Name+" is ready to collect."
	})
}

func TestOnlyTheMoveToReadyTextsTheCustomer(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	sent := notificationtest.New(client)

	client.ActingAs(&user).WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "PRINTING"}).AssertValid()
	client.ActingAs(&user).WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"payment_status": "PAID"}).AssertValid()

	sent.AssertNothingSent()
}

func TestCustomersWithoutAUsablePhoneArentTexted(t *testing.T) {
	for _, phone := range []string{"", "01-4412345", "12345"} {
		t.Run(phone, func(t *testing.T) {
			client := newClient(t)
			shop := openShop(t, client)
			user := staffOf(client, shop)
			order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
			updateOrder(t, client, order, db.Values{"customer_phone": phone})
			sent := notificationtest.New(client)

			client.ActingAs(&user).WithoutRedirects().
				PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "READY"}).
				AssertValid()

			client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "READY"})
			sent.AssertNothingSent()
		})
	}
}

func TestTheReadyListenerSkipsOtherMoves(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	sent := notificationtest.New(client)

	err := listeners.NotifyCustomerWhenReady(client.Context(), events.OrderStatusChanged{
		ShopID:        shop.ID,
		Code:          "ABCDE",
		CustomerPhone: "9800000000",
		From:          models.Ready,
		To:            models.Collected,
	})
	if err != nil {
		t.Fatal(err)
	}

	sent.AssertNothingSent()
}

func TestAFailingReadyTextNeverBlocksTheStatusChange(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"SMS_SENDER": "telnyx",
		"SMS_FROM":   "+15555550100",
		"TELNYX_KEY": "KEY-test",
	}))
	httpclienttest.New(client).PreventStrayRequests().Respond("*", httpclienttest.Status(500))
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&user).WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "READY"}).
		AssertValid()

	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "READY"})
}

func TestCustomerPhonesAreReadAsNepaliNumbers(t *testing.T) {
	cases := map[string]string{
		"9800000000":        "+9779800000000",
		"980-000-0000":      "+9779800000000",
		" 98 0000 0000 ":    "+9779800000000",
		"9779800000000":     "+9779800000000",
		"+977 980 000 0000": "+9779800000000",
		"009779800000000":   "+9779800000000",
		"+1 555 555 0123":   "+15555550123",
		"":                  "",
		"01-4412345":        "",
		"12345":             "",
		"+0123":             "",
	}
	for typed, want := range cases {
		got, ok := notifications.SMSNumber(typed)
		if got != want || ok != (want != "") {
			t.Errorf("SMSNumber(%q) = %q, %v; want %q", typed, got, ok, want)
		}
	}
}
