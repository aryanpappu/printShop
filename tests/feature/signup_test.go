package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func signupClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"SIGNUP_ENABLED": "true"}))
}

func signupForm() url.Values {
	return url.Values{
		"shop_name":             {"Naya Print House"},
		"slug":                  {"naya-print"},
		"address":               {"Bagbazar, Kathmandu"},
		"phone":                 {"01-4222222"},
		"owner_name":            {"Hari Thapa"},
		"email":                 {"Hari@Naya.example"},
		"password":              {"first-login-pass"},
		"password_confirmation": {"first-login-pass"},
		"terms":                 {"1"},
		"website":               {""},
	}
}

func TestSignUpIsOffUnlessSwitchedOn(t *testing.T) {
	client := newClient(t)

	client.Get("/signup").AssertNotFound()
	client.Post("/signup", signupForm()).AssertNotFound()
	client.AssertDatabaseCount("shops", 0)
	client.Get("/login").AssertOK().AssertProp("signup_enabled", false)
}

func TestAShopSignsItselfUpAndWaitsForApproval(t *testing.T) {
	client := signupClient(t)

	client.Get("/signup").AssertOK().AssertInertia("Signup")
	client.Get("/login").AssertOK().AssertProp("signup_enabled", true)

	client.WithoutRedirects().Post("/signup", signupForm()).
		AssertValid().
		AssertRedirectToRoute("settings.edit")

	shop, err := model.Query[models.Shop]().WhereEq("slug", "naya-print").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shop.Status != models.ShopPending || shop.AcceptingOrders == nil || *shop.AcceptingOrders || shop.IsAcceptingOrders() {
		t.Fatalf("new shop = %+v", shop)
	}
	client.AssertDatabaseHas("users", db.Values{"email": "hari@naya.example", "shop_id": shop.ID, "role": "owner", "super_admin": false})
	client.AssertDatabaseHas("audit_logs", db.Values{"shop_id": shop.ID, "action": "shop.signup"})

	// The owner is signed in and can set up prices, with a notice.
	client.Get("/staff/settings").AssertOK().AssertProp("shop_status", "pending")

	// Customers can't order yet, and the shop isn't listed.
	guest := client.NewBrowser()
	guest.Get("/s/naya-print").AssertOK().AssertProp("shop.accepting_orders", false)
	guest.WithHeader("Accept", "application/json").Upload("/api/shops/naya-print/uploads", nil, pdfFile("a.pdf", 1)).AssertClientError()
}

func TestSignUpIsValidated(t *testing.T) {
	client := signupClient(t)
	taken := openShop(t, client)

	cases := []struct {
		field  string
		change func(url.Values)
	}{
		{"terms", func(f url.Values) { f.Del("terms") }},
		{"slug", func(f url.Values) { f.Set("slug", "Bad Slug!") }},
		{"slug", func(f url.Values) { f.Set("slug", taken.Slug) }},
		{"slug", func(f url.Values) { f.Set("slug", "admin") }},
		{"email", func(f url.Values) { f.Set("email", "not-an-email") }},
		{"password", func(f url.Values) { f.Set("password_confirmation", "something-else") }},
		{"phone", func(f url.Values) { f.Set("phone", "") }},
		{"shop_name", func(f url.Values) { f.Set("shop_name", "   ") }},
		{"owner_name", func(f url.Values) { f.Set("owner_name", "") }},
	}
	for i, c := range cases {
		form := signupForm()
		c.change(form)
		// Each from its own address, so the sign-up limit doesn't get in
		// the way.
		client.NewBrowser().WithIP(fmt.Sprintf("10.0.0.%d", i+1)).From("/signup").
			Post("/signup", form).AssertRedirectBackWithErrors(c.field)
	}

	client.AssertDatabaseCount("shops", 1)
}

func TestTheSignUpHoneypotCreatesNothing(t *testing.T) {
	client := signupClient(t)

	form := signupForm()
	form.Set("website", "https://spam.example")
	client.WithoutRedirects().Post("/signup", form).AssertRedirectToRoute("login").AssertGuest()

	client.AssertDatabaseCount("shops", 0)
	client.AssertDatabaseMissing("users", db.Values{"email": "hari@naya.example"})
}

func TestSignUpIsRateLimited(t *testing.T) {
	client := signupClient(t)

	for range 6 {
		form := signupForm()
		form.Set("slug", "x")
		client.NewBrowser().Post("/signup", form)
	}
	client.NewBrowser().Post("/signup", signupForm()).AssertTooManyRequests()
	client.AssertDatabaseCount("shops", 0)
}

func TestThePlatformAdminApprovesAndSuspendsShops(t *testing.T) {
	client := signupClient(t)
	client.Post("/signup", signupForm())
	shop, err := model.Query[models.Shop]().WhereEq("slug", "naya-print").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	owner, err := model.Query[models.User]().WhereEq("shop_id", shop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	admin := platformAdmin(client)
	client.ActingAs(&admin).Get("/admin").AssertOK().AssertProp("shops.0.status", "pending")

	// The shop's own owner can't approve it.
	client.ActingAs(&owner).PutJSON("/admin/shops/naya-print/status", map[string]any{"status": "active"}).AssertForbidden()
	client.ActingAs(&admin).PutJSON("/admin/shops/naya-print/status", map[string]any{"status": "pending"}).
		AssertUnprocessable().AssertInvalid("status")

	client.ActingAs(&admin).WithoutRedirects().
		PutJSON("/admin/shops/naya-print/status", map[string]any{"status": "active"}).
		AssertRedirectToRoute("admin")
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "status": "active", "accepting_orders": true})
	client.AssertDatabaseHas("audit_logs", db.Values{"shop_id": shop.ID, "user_id": admin.ID, "action": "shop.approved"})
	client.NewBrowser().Get("/s/naya-print").AssertOK().AssertProp("shop.accepting_orders", true)

	client.ActingAs(&admin).WithoutRedirects().
		PutJSON("/admin/shops/naya-print/status", map[string]any{"status": "suspended"}).
		AssertRedirectToRoute("admin")
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "status": "suspended"})
	client.AssertDatabaseHas("audit_logs", db.Values{"shop_id": shop.ID, "action": "shop.suspended"})

	// A suspended shop takes no orders and drops out of the directory.
	client.NewBrowser().Get("/s/naya-print").AssertOK().AssertProp("shop.accepting_orders", false)
	client.ActingAs(&owner).Get("/staff").AssertOK().AssertProp("shop_status", "suspended")
}
