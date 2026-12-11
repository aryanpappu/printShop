package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
)

func TestOnlyPlatformAdminsSeeTheAdminArea(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.WithoutRedirects().Get("/admin").AssertRedirect("/login")
	client.ActingAs(&owner).Get("/admin").AssertForbidden()
	client.ActingAs(&owner).PostJSON("/admin/shops", newShopBody()).AssertForbidden()
	client.ActingAs(&owner).PatchJSON("/admin/shops/"+shop.Slug, map[string]any{"accepting_orders": false}).AssertForbidden()

	client.AssertDatabaseMissing("shops", db.Values{"slug": "naya-print"})
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "accepting_orders": true})
}

func TestAdminsSeeEveryShopWithItsOrderCounts(t *testing.T) {
	client := newClient(t)
	busy := openShop(t, client, func(s *models.Shop) { s.Name = "Alpha Prints" })
	quiet := openShop(t, client, func(s *models.Shop) { s.Name = "Beta Copies" })
	ownerOf(client, busy)
	staffOf(client, busy)
	admin := platformAdmin(client)

	placeOrder(t, client, busy, pdfFile("a.pdf", 1))
	collected := placeOrder(t, client, busy, pdfFile("b.pdf", 1))
	updateOrder(t, client, collected, db.Values{"status": models.Collected})

	client.ActingAs(&admin).Get("/admin").
		AssertOK().
		AssertInertia("Admin/Shops").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("shops", 2).
				Equals("shops.0.id", busy.ID).
				Equals("shops.0.orders_count", 2).
				Equals("shops.0.open_orders_count", 1).
				Equals("shops.0.members_count", 2).
				Equals("shops.1.id", quiet.ID).
				Equals("shops.1.orders_count", 0)
		})
}

func newShopBody() map[string]any {
	return map[string]any{
		"name":           "Naya Print",
		"slug":           "naya-print",
		"address":        "Bagbazar, Kathmandu",
		"phone":          "01-4222222",
		"owner_name":     "Hari Shrestha",
		"owner_email":    "Hari@Naya.example",
		"owner_password": "first-login-pass",
	}
}

func TestAdminsCanOpenAShopWithItsOwner(t *testing.T) {
	client := newClient(t)
	admin := platformAdmin(client)

	client.ActingAs(&admin).WithoutRedirects().PostJSON("/admin/shops", newShopBody()).
		AssertRedirectToRoute("admin")

	shop, err := model.Query[models.Shop]().WhereEq("slug", "naya-print").First(client.Context())
	if err != nil {
		t.Fatalf("load shop: %v", err)
	}
	if shop.Name != "Naya Print" || shop.Address != "Bagbazar, Kathmandu" || shop.Phone != "01-4222222" {
		t.Errorf("the shop is %+v", shop)
	}
	rates, err := shop.Rates(client.Context())
	if err != nil || len(rates.PerPage) == 0 {
		t.Errorf("the shop has no starting prices (%v)", err)
	}

	client.AssertDatabaseHas("users", db.Values{
		"email": "hari@naya.example", "name": "Hari Shrestha", "shop_id": shop.ID, "role": "owner", "super_admin": false,
	})

	client.WithoutRedirects().
		Post("/login", url.Values{"email": {"hari@naya.example"}, "password": {"first-login-pass"}}).
		AssertRedirectToRoute("dashboard")
}

func TestANewShopNeedsValidDetails(t *testing.T) {
	client := newClient(t)
	admin := platformAdmin(client)
	taken := openShop(t, client)

	client.ActingAs(&admin).PostJSON("/admin/shops", map[string]any{
		"name": "", "slug": "Bad Slug!", "phone": "call me", "owner_name": "", "owner_email": "nope", "owner_password": "short",
	}).AssertUnprocessable().AssertInvalid("name", "slug", "phone", "owner_name", "owner_email", "owner_password")

	body := newShopBody()
	body["slug"] = taken.Slug
	body["owner_email"] = admin.Email
	client.ActingAs(&admin).PostJSON("/admin/shops", body).
		AssertUnprocessable().
		AssertInvalidMessage("slug", "already uses").
		AssertInvalidMessage("owner_email", "already has an account")

	client.AssertDatabaseCount("shops", 1)
	client.AssertDatabaseCount("users", 1)
}

func TestAdminsCanPauseAndResumeAShop(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	admin := platformAdmin(client)

	client.ActingAs(&admin).WithoutRedirects().
		PatchJSON("/admin/shops/"+shop.Slug, map[string]any{"accepting_orders": false}).
		AssertRedirectToRoute("admin")
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "accepting_orders": false})

	client.PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", nil, nil)).
		AssertUnprocessable().AssertInvalid("shop")

	client.ActingAs(&admin).WithoutRedirects().
		PatchJSON("/admin/shops/"+shop.Slug, map[string]any{"accepting_orders": true}).AssertValid()
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "accepting_orders": true})

	client.ActingAs(&admin).PatchJSON("/admin/shops/"+shop.Slug, map[string]any{}).
		AssertUnprocessable().AssertInvalid("accepting_orders")
	client.ActingAs(&admin).PatchJSON("/admin/shops/no-such-shop", map[string]any{"accepting_orders": true}).
		AssertNotFound()
}

func TestAdminsWithoutAShopLandOnTheAdminArea(t *testing.T) {
	client := newClient(t)
	admin := platformAdmin(client)

	client.WithoutRedirects().
		Post("/login", url.Values{"email": {admin.Email}, "password": {"password"}}).
		AssertRedirectToRoute("admin").
		AssertAuthenticatedAs(&admin)

	client.ActingAs(&admin).WithoutRedirects().Get("/staff").AssertRedirectToRoute("admin")
}

func TestAdminsWhoWorkAtAShopStillLandOnTheQueue(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	admin := staffOf(client, shop, func(u *models.User) { u.SuperAdmin = true })

	client.WithoutRedirects().
		Post("/login", url.Values{"email": {admin.Email}, "password": {"password"}}).
		AssertRedirectToRoute("dashboard")
	client.ActingAs(&admin).Get("/admin").AssertOK()
}

func TestTheSeederAddsThePlatformAdminFromTheEnvironment(t *testing.T) {
	t.Setenv("SEED_ADMIN_EMAIL", "Admin@Chhapo.example")
	t.Setenv("SEED_ADMIN_PASSWORD", "admin-secret-1")
	client := newClient(t)

	client.Seed().Seed()

	client.AssertDatabaseHas("users", db.Values{"email": "admin@chhapo.example", "super_admin": true, "shop_id": nil})
	client.AssertDatabaseHas("users", db.Values{"email": "owner@chhapo.test", "role": "owner", "super_admin": false})
	client.AssertDatabaseHas("users", db.Values{"email": "staff@chhapo.test", "role": "staff", "super_admin": false})
	client.AssertDatabaseCount("users", 3)
	client.AssertDatabaseCount("shops", 1)

	client.WithoutRedirects().
		Post("/login", url.Values{"email": {"admin@chhapo.example"}, "password": {"admin-secret-1"}}).
		AssertRedirectToRoute("admin")
}

func TestTheSeederSkipsTheAdminWithoutCredentials(t *testing.T) {
	t.Setenv("SEED_ADMIN_EMAIL", "")
	t.Setenv("SEED_ADMIN_PASSWORD", "")
	client := newClient(t)

	client.Seed()

	// Only the demo shop's owner and staff logins.
	client.AssertDatabaseCount("users", 2)
	client.AssertDatabaseMissing("users", db.Values{"super_admin": true})
}
