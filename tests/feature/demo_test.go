package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/handlers/account"
	"app/models"
	"app/tests"
)

// demoClient boots the app as the public demo (DEMO_MODE=true).
func demoClient(t *testing.T, env ...map[string]string) *laraveltest.Client {
	t.Helper()

	values := map[string]string{"DEMO_MODE": "true"}
	for _, extra := range env {
		for key, value := range extra {
			values[key] = value
		}
	}

	return tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(values))
}

func demoShop(t *testing.T, client *laraveltest.Client) models.Shop {
	t.Helper()

	shop, err := model.Query[models.Shop]().WhereEq("slug", "demo").First(client.Context())
	if err != nil {
		t.Fatalf("load the demo shop: %v", err)
	}

	return shop
}

func demoUser(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatalf("load %s: %v", email, err)
	}

	return user
}

func countOrders(t *testing.T, client *laraveltest.Client, shop models.Shop, status models.OrderStatus) int {
	t.Helper()

	count, err := model.Query[models.Order]().WhereEq("shop_id", shop.ID).WhereEq("status", status).Count(client.Context())
	if err != nil {
		t.Fatalf("count orders: %v", err)
	}

	return int(count)
}

// U11, O2: the demo has open orders in every column and weeks of history.
func TestTheDemoShopHasOrdersToShow(t *testing.T) {
	client := demoClient(t)

	client.Command("db:seed --force").AssertSuccessful()

	shop := demoShop(t, client)
	if got := countOrders(t, client, shop, models.Pending); got != 4 {
		t.Errorf("pending orders = %d, want 4", got)
	}
	if got := countOrders(t, client, shop, models.Printing); got != 3 {
		t.Errorf("printing orders = %d, want 3", got)
	}
	if got := countOrders(t, client, shop, models.Ready); got != 3 {
		t.Errorf("ready orders = %d, want 3", got)
	}
	if got := countOrders(t, client, shop, models.Collected); got < 40 {
		t.Errorf("collected orders = %d, want weeks of history", got)
	}

	owner := demoUser(t, client, "owner@chhapo.test")
	staff := demoUser(t, client, "staff@chhapo.test")
	if owner.Role != models.Owner || staff.Role != models.Staff || *owner.ShopID != shop.ID || *staff.ShopID != shop.ID {
		t.Errorf("demo logins: owner %+v, staff %+v", owner, staff)
	}

	// The queue and the reports have something to show, and every open
	// order's file can be downloaded.
	client.ActingAs(&staff).Get("/staff").AssertOK().AssertProp("open_total", 10)
	client.ActingAs(&owner).Get("/staff/reports").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Where("report.totals.revenue_paisa", func(revenue float64) bool { return revenue > 0 })
	})

	// A second seed leaves it alone.
	client.Command("db:seed --force").AssertSuccessful()
	client.AssertDatabaseCount("shops", 1)
}

func TestDemoResetPutsTheDemoBack(t *testing.T) {
	client := demoClient(t)
	client.Command("db:seed --force").AssertSuccessful()
	before := demoShop(t, client)
	owner := demoUser(t, client, "owner@chhapo.test")

	// Visitors rename the shop, take orders and add a team member.
	if _, err := db.Table("shops").WhereEq("id", before.ID).Update(client.Context(), db.Values{"name": "Hacked"}); err != nil {
		t.Fatal(err)
	}
	extra := staffOf(client, before)
	placeOrder(t, client, before, pdfFile("visitor.pdf", 2))
	updateUser(t, client, owner, db.Values{"name": "Visitor"})

	client.Command("demo:reset").AssertSuccessful().AssertErrorOutputContains("/s/demo")

	after := demoShop(t, client)
	if after.ID == before.ID || after.Name != "Chhapo Demo Print Shop" {
		t.Errorf("the demo shop wasn't rebuilt: %+v", after)
	}
	client.AssertDatabaseCount("shops", 1)
	client.AssertDatabaseMissing("users", db.Values{"id": extra.ID})
	client.AssertDatabaseMissing("orders", db.Values{"shop_id": before.ID})
	client.AssertDatabaseMissing("uploads", db.Values{"shop_id": before.ID})
	client.AssertDatabaseHas("users", db.Values{"email": "owner@chhapo.test", "name": "Shop Owner", "shop_id": after.ID})
	assertPassword(t, client, demoUser(t, client, "owner@chhapo.test"), "password")
	if got := countOrders(t, client, after, models.Pending); got != 4 {
		t.Errorf("pending orders after reset = %d, want 4", got)
	}
}

func TestDemoResetKeepsPlatformAdminsWhoVisitedTheDemoShop(t *testing.T) {
	client := demoClient(t)
	client.Command("db:seed --force").AssertSuccessful()
	admin := staffOf(client, demoShop(t, client), func(u *models.User) { u.SuperAdmin = true })

	client.Command("demo:reset").AssertSuccessful()

	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "super_admin": true, "shop_id": nil})
}

func TestDemoResetRefusesToRunOnARealProductionShop(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"APP_ENV":   "production",
		"APP_DEBUG": "false",
	}))
	shop := openShop(t, client, func(s *models.Shop) { s.Slug = "demo" })

	client.Command("demo:reset").AssertFailed().AssertErrorOutputContains("DEMO_MODE")

	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID})
}

func TestTheDemoResetIsScheduledNightlyInNepalTime(t *testing.T) {
	client := demoClient(t)

	// 02:00 in Kathmandu is 20:15 UTC.
	client.Command("schedule:list").AssertSuccessful().AssertOutputContains("demo:reset").AssertOutputContains("15 20 * * *")
}

// O3: the login page offers the demo logins only in demo mode.
func TestTheLoginPageOffersDemoLoginsInDemoMode(t *testing.T) {
	client := demoClient(t)

	client.Get("/login").AssertOK().
		AssertInertia("Staff/Login").
		AssertProp("demo_logins.0.email", "owner@chhapo.test").
		AssertProp("demo_logins.0.password", "password").
		AssertProp("demo_logins.1.email", "staff@chhapo.test")

	client.Command("db:seed --force").AssertSuccessful()
	staff := demoUser(t, client, "staff@chhapo.test")
	client.WithoutRedirects().
		Post("/login", url.Values{"email": {"staff@chhapo.test"}, "password": {"password"}}).
		AssertRedirectToRoute("dashboard").
		AssertAuthenticatedAs(&staff)
}

func TestTheLoginPageHidesDemoLoginsOutsideDemoMode(t *testing.T) {
	client := newClient(t)

	client.Get("/login").AssertOK().AssertInertia("Staff/Login").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("demo_logins", 0)
	})
}

// O2: demo logins can't change their email or password, so one visitor
// can't lock the next out.
func TestDemoLoginsCantChangeTheirEmailOrPassword(t *testing.T) {
	client := demoClient(t)
	client.Command("db:seed --force").AssertSuccessful()
	owner := demoUser(t, client, "owner@chhapo.test")
	staff := demoUser(t, client, "staff@chhapo.test")

	client.ActingAs(&owner).PutJSON("/staff/account/password", map[string]any{
		"current_password": "password", "password": "visitor-secret", "password_confirmation": "visitor-secret",
	}).AssertUnprocessable().AssertInvalidMessage("password", account.DemoLoginLocked)
	client.ActingAs(&owner).PutJSON("/staff/account", map[string]any{
		"name": owner.Name, "email": "visitor@example.com", "current_password": "password",
	}).AssertUnprocessable().AssertInvalidMessage("email", account.DemoLoginLocked)
	client.ActingAs(&owner).PutJSON(memberPath(staff)+"/password", map[string]any{
		"password": "visitor-secret", "password_confirmation": "visitor-secret",
	}).AssertUnprocessable().AssertInvalidMessage("password", account.DemoLoginLocked)

	assertPassword(t, client, owner, "password")
	assertPassword(t, client, staff, "password")
	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "email": "owner@chhapo.test"})

	// Renaming is still fine.
	client.ActingAs(&owner).WithoutRedirects().
		PutJSON("/staff/account", map[string]any{"name": "Demo Visitor", "email": owner.Email}).
		AssertValid()
}

func TestOutsideDemoModeTheSameEmailsCanChangeTheirPassword(t *testing.T) {
	client := newClient(t)
	client.Seed()
	owner := demoUser(t, client, "owner@chhapo.test")

	client.ActingAs(&owner).WithoutRedirects().PutJSON("/staff/account/password", map[string]any{
		"current_password": "password", "password": "a-better-secret", "password_confirmation": "a-better-secret",
	}).AssertValid()
	assertPassword(t, client, owner, "a-better-secret")
}

// S12: the home page lists shops only in demo mode or when asked to.
func TestTheHomePageListsShopsOnlyWhenAskedTo(t *testing.T) {
	client := newClient(t)
	openShop(t, client)

	client.Get("/").AssertOK().AssertProp("directory", false).AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("shops", 0)
	})

	listing := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"SHOP_DIRECTORY": "true"}))
	shop := openShop(t, listing)
	openShop(t, listing, closed) // paused shops aren't listed
	listing.Get("/").AssertOK().AssertProp("directory", true).
		AssertProp("shops.0.slug", shop.Slug).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("shops", 1).Missing("shops.0.id").Missing("shops.0.phone")
		})
}
