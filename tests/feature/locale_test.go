package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/notificationtest"
	"go.laravel.com/sms"

	"app/models"
	"app/notifications"
)

// The language contract the app and the browser tests rely on: the lang
// cookie ("en" or "ne") wins, ?lang= sets it, and without it customer pages
// speak Nepali and staff pages English. The page gets it as the locale prop
// and on <html lang>.

func TestCustomerPagesSpeakNepaliByDefault(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	for _, page := range []string{"/", "/s/" + shop.Slug} {
		client.Get(page).AssertOK().
			AssertProp("locale", "ne").
			AssertSee(`<html lang="ne">`).
			AssertCookieMissing("lang")
	}
}

func TestStaffPagesSpeakEnglishByDefault(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.Get("/login").AssertOK().AssertProp("locale", "en").AssertSee(`<html lang="en">`)
	client.ActingAs(&user).Get("/staff").AssertOK().AssertProp("locale", "en")
}

func TestTheLangCookieChoosesTheLanguageEverywhere(t *testing.T) {
	client := newClient(t)

	client.WithCookie("lang", "en").Get("/").AssertProp("locale", "en").AssertSee(`<html lang="en">`)
	client.WithCookie("lang", "ne").Get("/login").AssertProp("locale", "ne").AssertSee(`<html lang="ne">`)
	// Anything else is ignored, so the area's default applies.
	client.WithCookie("lang", "fr").Get("/login").AssertProp("locale", "en")
}

func TestTheLangQueryChoosesAndRemembersTheLanguage(t *testing.T) {
	client := newClient(t)

	client.Get("/login?lang=ne").AssertOK().AssertProp("locale", "ne").AssertCookie("lang", "ne")
	// The cookie stays in the client's jar, so the next page keeps it.
	client.Get("/login").AssertProp("locale", "ne")

	client.Get("/?lang=en").AssertProp("locale", "en").AssertCookie("lang", "en")
	client.Get("/").AssertProp("locale", "en")

	client.Get("/?lang=xx").AssertProp("locale", "en").AssertCookieMissing("lang")
}

func TestTheLangCookieIsReadableByThePage(t *testing.T) {
	client := newClient(t)

	// The language menu writes the cookie in the browser, so it must be
	// neither encrypted nor HTTP-only.
	set := client.Get("/?lang=ne").Cookie("lang")
	if set == nil || set.Value != "ne" || set.HttpOnly || set.Path != "/" {
		t.Fatalf("lang cookie = %+v, want a plain, readable ne on /", set)
	}
}

func TestOrderErrorsFollowTheCustomersLanguage(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	path := "/s/" + shop.Slug + "/orders"
	body := orderBody("PER_FILE", nil, nil)
	body["customer_phone"] = "12345"

	// Without a choice, form errors stay in English (the server's default).
	client.WithHeader("Accept", "application/json").PostJSON(path, body).
		AssertUnprocessable().
		AssertInvalidMessage("customer_phone", "Enter a 10-digit mobile number that starts with 98 or 97, or leave it empty.")

	// The app's own pages name their language in X-Locale.
	client.WithHeader("Accept", "application/json").WithHeader("X-Locale", "ne").PostJSON(path, body).
		AssertUnprocessable().
		AssertInvalidMessage("customer_phone", "९८ वा ९७ बाट सुरु हुने १० अङ्कको मोबाइल नम्बर लेख्नुहोस्, वा खाली छोड्नुहोस्।")

	// So does the lang cookie, which wins over the header.
	body["customer_phone"] = ""
	client.WithHeader("Accept", "application/json").WithCookie("lang", "ne").WithHeader("X-Locale", "en").
		PostJSON(path, body).
		AssertUnprocessable().
		AssertInvalidMessage("items", "प्रिन्ट गर्न कम्तीमा एउटा फाइल थप्नुहोस्।")
}

func TestFrameworkValidationMessagesAreTranslated(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	body := orderBody("PER_FILE", nil, nil)
	delete(body, "customer_name")

	client.WithHeader("Accept", "application/json").WithHeader("X-Locale", "ne").
		PostJSON("/s/"+shop.Slug+"/orders", body).
		AssertUnprocessable().
		AssertInvalidMessage("customer_name", "चाहिन्छ")
}

func TestUploadErrorsFollowTheCustomersLanguage(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.WithHeader("Accept", "application/json").WithHeader("X-Locale", "ne").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil, pdfFile("notes.pdf", 0)).
		AssertUnprocessable().
		AssertInvalidMessage("file", "यो फाइल पढ्न सकिएन।")
}

func TestStaffToastsFollowTheLanguage(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&user).WithCookie("lang", "ne").From("/staff").
		Patch("/staff/orders/"+order.ID.String(), map[string][]string{"status": {"PRINTING"}}).
		AssertFlash("toast", "अर्डर "+order.Code+" अपडेट भयो।")

	client.ActingAs(&user).WithCookie("lang", "en").From("/staff").
		Patch("/staff/orders/"+order.ID.String(), map[string][]string{"status": {"READY"}}).
		AssertFlash("toast", "Order "+order.Code+" updated.")
}

func TestOrdersRememberTheLanguageTheyWerePlacedIn(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	english := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	client.AssertDatabaseHas("orders", db.Values{"id": english.ID, "locale": "en"})

	client.SetCookie("lang", "ne")
	nepali := placeOrder(t, client, shop, pdfFile("b.pdf", 1))
	client.AssertDatabaseHas("orders", db.Values{"id": nepali.ID, "locale": "ne"})
}

func TestTheReadyTextIsInTheLanguageTheOrderWasPlacedIn(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client, func(s *models.Shop) { s.Name = "Bhaktapur Prints" })
	user := staffOf(client, shop)
	client.SetCookie("lang", "ne")
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	sent := notificationtest.New(client)

	// Staff work in English; the customer still gets Nepali.
	client.ActingAs(&user).WithCookie("lang", "en").WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "READY"}).
		AssertValid()

	sent.AssertSentTimes[notifications.OrderReady](1)
	sent.AssertSent(func(ready notificationtest.Sent[notifications.OrderReady]) bool {
		text, ok := ready.Message[sms.Text]()

		return ok && text.Body == "Chhapo: Bhaktapur Prints मा तपाईंको अर्डर "+order.Code+" तयार छ। लिन आउनुहोस्।"
	})
}

func TestFormErrorsOnPagesFollowTheLanguage(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	page := "/s/" + shop.Slug

	// A plain form post (no JSON) redirects back with the errors for the page.
	client.WithCookie("lang", "ne").From(page).WithoutRedirects().
		Post(page+"/orders", url.Values{"customer_name": {"Sita"}, "paper_size": {"A4"}, "mode": {"PER_FILE"}}).
		AssertRedirect(page).
		AssertInvalidMessage("items", "प्रिन्ट गर्न कम्तीमा एउटा फाइल थप्नुहोस्।")
}

func TestErrorPagesFollowTheLanguage(t *testing.T) {
	client := newClient(t)

	client.Get("/orders/00000000-0000-4000-8000-000000000000").AssertNotFound().AssertProp("locale", "ne")
	client.WithCookie("lang", "en").Get("/orders/00000000-0000-4000-8000-000000000000").AssertNotFound().AssertProp("locale", "en")
}
