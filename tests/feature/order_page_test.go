package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestTheOrderPageTellsTheBrowserTheUploadSizeLimit(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.Get("/s/"+shop.Slug).AssertOK().AssertProp("max_upload_kb", 25*1024)
}

func TestOrdersAcceptNepaliMobileNumbersOrNoNumber(t *testing.T) {
	for _, phone := range []string{"", "9812345678", "9712345678", "+977 9812345678", "9779812345678", "980-000-1234", "980 000 1234"} {
		t.Run(phone, func(t *testing.T) {
			client := newClient(t)
			shop := openShop(t, client)
			up := upload(t, client, shop, pdfFile("cv.pdf", 1))

			body := orderBody("PER_FILE", []item{{UploadID: up.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"}}, nil)
			body["customer_phone"] = phone

			client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", body).AssertRedirectContains("/orders/")
		})
	}
}

func TestOrdersRefusePhoneNumbersThatCantGetAText(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	up := upload(t, client, shop, pdfFile("cv.pdf", 1))

	// A landline, a number one digit short, one a digit too long and a
	// number that isn't a Nepali mobile.
	for _, phone := range []string{"014412345", "981234567", "98123456789", "9612345678", "+1 415 555 0100"} {
		body := orderBody("PER_FILE", []item{{UploadID: up.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"}}, nil)
		body["customer_phone"] = phone

		client.PostJSON("/s/"+shop.Slug+"/orders", body).
			AssertUnprocessable().
			AssertInvalidMessage("customer_phone", "starts with 98 or 97")
	}
	client.AssertDatabaseCount("orders", 0)
}

func TestItemErrorsNameTheFieldInPlainWords(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	up := upload(t, client, shop, pdfFile("cv.pdf", 1))

	body := orderBody("PER_FILE", nil, nil)
	body["items"] = []map[string]any{{"upload_id": up.ID, "copies": 2.5, "color_mode": "BW", "sides": "SINGLE", "binding": "NONE"}}

	client.PostJSON("/s/"+shop.Slug+"/orders", body).
		AssertUnprocessable().
		AssertInvalidMessage("items.0.copies", "copies")
}

func TestTheStatusPageShowsHowManyOrdersAreAhead(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	start := time.Now().Add(-time.Hour)

	reportOrder(t, client, shop, "AAAA1", start, nil)
	reportOrder(t, client, shop, "AAAA2", start.Add(time.Minute), func(o *models.Order) { o.Status = models.Printing })
	reportOrder(t, client, shop, "AAAA3", start.Add(2*time.Minute), func(o *models.Order) { o.Status = models.Ready })
	reportOrder(t, client, shop, "AAAA4", start.Add(3*time.Minute), func(o *models.Order) { o.Status = models.Collected })
	reportOrder(t, client, other, "BBBB1", start.Add(4*time.Minute), nil)
	mine := reportOrder(t, client, shop, "AAAA5", start.Add(5*time.Minute), nil)
	reportOrder(t, client, shop, "AAAA6", start.Add(6*time.Minute), nil)

	// Only the waiting and printing orders of the same shop placed earlier count.
	client.Get("/orders/"+mine.ID.String()).AssertOK().AssertProp("queue_ahead", 2)
}

func TestTheStatusPageHasNoQueuePlaceOnceTheOrderIsReady(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	start := time.Now().Add(-time.Hour)

	reportOrder(t, client, shop, "AAAA1", start, nil)
	mine := reportOrder(t, client, shop, "AAAA2", start.Add(time.Minute), func(o *models.Order) { o.Status = models.Ready })

	client.Get("/orders/"+mine.ID.String()).AssertOK().AssertProp("queue_ahead", nil)
}

func TestTheStatusPageShowsTheShopsContactDetails(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client, func(s *models.Shop) {
		s.Phone = "01-4412345"
		s.Address = "Putalisadak, Kathmandu"
	})
	order := placeOrder(t, client, shop, pdfFile("cv.pdf", 1))

	client.Get("/orders/"+order.ID.String()).
		AssertOK().
		AssertProp("order.shop.phone", "01-4412345").
		AssertProp("order.shop.address", "Putalisadak, Kathmandu").
		AssertProp("queue_ahead", 0)
}

// publicClient boots the app with a public APP_URL that differs from the host
// the test requests arrive on.
func publicClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"APP_URL": "https://print.example.com"}))
}

func TestTheQRPosterLinksToThePublicAppURL(t *testing.T) {
	client := publicClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).Get("/staff/settings").
		AssertOK().
		AssertInertia("Staff/Settings").
		AssertProp("order_url", "https://print.example.com/s/"+shop.Slug)
}

func TestTheAdminShopListLinksToEachPublicOrderPage(t *testing.T) {
	client := publicClient(t)
	shop := openShop(t, client)
	admin := platformAdmin(client)

	client.ActingAs(&admin).Get("/admin").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("shops", 1).Equals("shops.0.order_url", "https://print.example.com/s/"+shop.Slug)
		})
}

func TestTheOrderPageOnlyListsOptionsTheShopPrices(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	body := settingsBody() // A4 BW/COLOR single-sided and stapling only
	body["accepting_orders"] = true
	client.ActingAs(&owner).WithoutRedirects().PutJSON("/staff/settings", body).AssertValid()

	// Unpriced options never reach the page, which is how it knows to hide them.
	client.Get("/s/" + shop.Slug).
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("prices.pages", 2).
				Equals("prices.pages.0.paper_size", "A4").
				Equals("prices.pages.1.paper_size", "A4").
				Count("prices.bindings", 1).
				Equals("prices.bindings.0.binding", "STAPLE")
		})
}
