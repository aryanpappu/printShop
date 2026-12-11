package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := newClient(t)

	client.WithoutRedirects().Get("/staff").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Staff/Login")
}

func TestStaffCanLogIn(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.WithoutRedirects().
		Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectToRoute("dashboard").
		AssertAuthenticatedAs(&user)
}

func TestStaffCantLogInWithTheWrongPassword(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.PostJSON("/login", map[string]any{"email": user.Email, "password": "wrong-password"}).
		AssertUnprocessable().
		AssertInvalid("email")
}

func TestTheQueueShowsTheShopsOpenAndFinishedOrders(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	user := staffOf(client, shop)

	waiting := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	collected := placeOrder(t, client, shop, pdfFile("b.pdf", 1))
	placeOrder(t, client, other, pdfFile("c.pdf", 1))
	updateOrder(t, client, collected, db.Values{"status": models.Collected})

	client.ActingAs(&user).Get("/staff").
		AssertOK().
		AssertInertia("Staff/Queue").
		AssertProp("shop.id", shop.ID).
		AssertProp("is_owner", false).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("open", 1).
				Equals("open.0.id", waiting.ID.String()).
				Equals("open.0.items.0.upload.original_name", "a.pdf").
				Count("finished", 1).
				Equals("finished.0.id", collected.ID.String())
		})
}

func TestTheQueueTellsOwnersApart(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := ownerOf(client, shop)

	client.ActingAs(&user).Get("/staff").AssertOK().AssertProp("is_owner", true)
}

func TestAUserWithoutAShopCantSeeAQueue(t *testing.T) {
	client := newClient(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/staff").AssertForbidden()
}

func TestStaffCanMoveAnOrderAlong(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&user).WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "PRINTING"}).
		AssertRedirect("/")
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "PRINTING", "payment_status": "UNPAID"})

	client.ActingAs(&user).WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "READY", "payment_status": "PAID"})
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "READY", "payment_status": "PAID"})
}

func TestStaffCanMarkAnOrderPaidWithoutMovingIt(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&user).WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"payment_status": "PAID"}).
		AssertValid()
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "PENDING", "payment_status": "PAID"})
}

func TestAnOrderCantMoveBackwardsOutOfAFinishedState(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	updateOrder(t, client, order, db.Values{"status": models.Collected})

	client.ActingAs(&user).
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "PENDING"}).
		AssertUnprocessable().
		AssertInvalidMessage("status", "can't move from COLLECTED to PENDING")
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "COLLECTED"})
}

func TestAnOrderStatusMustBeKnown(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&user).
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "LOST", "payment_status": "MAYBE"}).
		AssertUnprocessable().
		AssertInvalid("status", "payment_status")
}

func TestStaffCantTouchAnotherShopsOrders(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	user := staffOf(client, shop)
	order := placeOrder(t, client, other, pdfFile("a.pdf", 1))

	client.ActingAs(&user).
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "PRINTING"}).
		AssertNotFound()
	client.ActingAs(&user).
		Get("/staff/orders/" + order.ID.String() + "/files/" + strconv.FormatInt(order.Items[0].ID, 10)).
		AssertNotFound()
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "status": "PENDING"})
}

func TestStaffCanDownloadAnOrdersFile(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	file := pdfFile("thesis.pdf", 2)
	order := placeOrder(t, client, shop, file)

	res := client.ActingAs(&user).
		Get("/staff/orders/" + order.ID.String() + "/files/" + strconv.FormatInt(order.Items[0].ID, 10)).
		AssertOK().
		AssertDownload("thesis.pdf")
	if res.Body != string(file.Content) {
		t.Errorf("the download is %d bytes, want the %d bytes that were uploaded", len(res.Body), len(file.Content))
	}
}

func TestAFileMustBelongToTheOrder(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	first := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	second := placeOrder(t, client, shop, pdfFile("b.pdf", 1))

	client.ActingAs(&user).
		Get("/staff/orders/" + first.ID.String() + "/files/" + strconv.FormatInt(second.Items[0].ID, 10)).
		AssertNotFound()
}

func TestOnlyOwnersCanManageSettings(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.ActingAs(&user).Get("/staff/settings").AssertForbidden()
	client.ActingAs(&user).PutJSON("/staff/settings", settingsBody()).AssertForbidden()
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "name": shop.Name})
}

func TestAnOwnerCantManageAnotherShopsSettings(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := client.Create(factories.User.State(factories.ShopOwner))

	client.ActingAs(&user).Get("/staff/settings").AssertForbidden()
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "name": shop.Name})
}

func TestOwnersSeeTheirShopsSettings(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := ownerOf(client, shop)

	client.ActingAs(&user).Get("/staff/settings").
		AssertOK().
		AssertInertia("Staff/Settings").
		AssertProp("shop.slug", shop.Slug).
		AssertProp("prices.collage_sheet_fee", 2000).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("prices.pages", 12).Count("prices.bindings", 3)
		})
}

func settingsBody() map[string]any {
	return map[string]any{
		"name":              "Naya Print Pasal",
		"address":           "Putalisadak, Kathmandu",
		"phone":             "01-4444444",
		"accepting_orders":  false,
		"collage_sheet_fee": 1500,
		"pages": []map[string]any{
			{"paper_size": "A4", "color_mode": "BW", "sides": "SINGLE", "price_per_page": 300},
			{"paper_size": "A4", "color_mode": "COLOR", "sides": "SINGLE", "price_per_page": 1200},
		},
		"bindings": []map[string]any{
			{"binding": "STAPLE", "price": 700},
		},
	}
}

func TestOwnersCanUpdateTheirShopAndPrices(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := ownerOf(client, shop)

	client.ActingAs(&user).WithoutRedirects().PutJSON("/staff/settings", settingsBody()).AssertValid()

	client.AssertDatabaseHas("shops", db.Values{
		"id": shop.ID, "name": "Naya Print Pasal", "address": "Putalisadak, Kathmandu", "phone": "01-4444444",
		"accepting_orders": false, "collage_sheet_fee": 1500,
	})
	client.AssertDatabaseCount("price_rules", 2)
	client.AssertDatabaseHas("price_rules", db.Values{"shop_id": shop.ID, "paper_size": "A4", "color_mode": "BW", "sides": "SINGLE", "price_per_page": 300})
	client.AssertDatabaseCount("binding_prices", 1)
	client.AssertDatabaseHas("binding_prices", db.Values{"shop_id": shop.ID, "binding": "STAPLE", "price": 700})
}

func TestNewPricesApplyToNewOrders(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := ownerOf(client, shop)

	body := settingsBody()
	body["accepting_orders"] = true
	client.ActingAs(&user).WithoutRedirects().PutJSON("/staff/settings", body).AssertValid()

	doc := upload(t, client, shop, pdfFile("notes.pdf", 2))
	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", []item{
		{UploadID: doc.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "STAPLE"}, // 2 x 300 + 700
	}, nil)).AssertRedirectContains("/orders/")

	if order := latestOrder(t, client, shop); order.TotalPaisa != 1300 {
		t.Errorf("total is %d paisa, want 1300 at the new prices", order.TotalPaisa)
	}
}

func TestSettingsAreValidated(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := ownerOf(client, shop)

	client.ActingAs(&user).PutJSON("/staff/settings", map[string]any{"name": "", "pages": []any{}}).
		AssertUnprocessable().
		AssertInvalid("name", "pages")

	body := settingsBody()
	body["pages"] = []map[string]any{{"paper_size": "A5", "color_mode": "BW", "sides": "SINGLE", "price_per_page": 100}}
	client.ActingAs(&user).PutJSON("/staff/settings", body).AssertUnprocessable().AssertInvalid("pages")

	body = settingsBody()
	body["bindings"] = []map[string]any{{"binding": "NONE", "price": 100}}
	client.ActingAs(&user).PutJSON("/staff/settings", body).AssertUnprocessable().AssertInvalid("bindings")

	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "name": shop.Name})
}

// updateOrder changes an order directly, as if staff had already moved it.
func updateOrder(t *testing.T, client *laraveltest.Client, order models.Order, values db.Values) {
	t.Helper()

	if _, err := model.Query[models.Order]().WhereEq("id", order.ID).Update(client.Context(), values); err != nil {
		t.Fatalf("update order: %v", err)
	}
}
