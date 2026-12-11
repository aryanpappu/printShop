package feature_test

import (
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
)

func TestTheShopOrderPageShowsItsPrices(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.Get("/s/"+shop.Slug).
		AssertOK().
		AssertInertia("Orders/Create").
		AssertProp("shop.slug", shop.Slug).
		AssertProp("photos_per_collage_sheet", 12).
		AssertProp("prices.collage_sheet_fee", 2000).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("prices.pages", 12).
				Count("prices.bindings", 3).
				First("prices.pages", func(page *webtest.JSON) {
					page.Equals("paper_size", "A4").Equals("color_mode", "BW").Equals("sides", "SINGLE").Equals("price_per_page", 200)
				})
		})
}

func TestTheOrderPageOfAnUnknownShopIsNotFound(t *testing.T) {
	client := newClient(t)

	client.Get("/s/no-such-shop").AssertNotFound()
}

func TestPlacingAPerFileOrderPricesEachFileOnItsOwn(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("notes.pdf", 3))
	photo := upload(t, client, shop, photoFile("photo.png"))

	res := client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", []item{
		// 3 pages x 2 copies x 200 + staple 500 x 2 copies = 2200
		{UploadID: doc.ID, Copies: 2, ColorMode: "BW", Sides: "SINGLE", Binding: "STAPLE"},
		// 1 page x 1 copy x 800
		{UploadID: photo.ID, Copies: 1, ColorMode: "COLOR", Sides: "DOUBLE", Binding: "NONE"},
	}, nil))

	order := latestOrder(t, client, shop)
	res.AssertRedirect("/orders/" + order.ID.String())

	if order.TotalPaisa != 3000 {
		t.Errorf("total is %d paisa, want 3000", order.TotalPaisa)
	}
	if order.Status != models.Pending || order.PaymentStatus != models.Unpaid {
		t.Errorf("new order is %s/%s, want PENDING/UNPAID", order.Status, order.PaymentStatus)
	}
	if len(order.Code) != 5 {
		t.Errorf("order code %q should be 5 characters", order.Code)
	}
	client.AssertDatabaseHas("orders", db.Values{
		"id": order.ID, "customer_name": "Sita Sharma", "customer_phone": "9800000000", "paper_size": "A4", "mode": "PER_FILE",
	})
	client.AssertDatabaseHas("order_items", db.Values{"order_id": order.ID, "upload_id": doc.ID, "copies": 2, "binding": "STAPLE", "page_count": 3, "subtotal_paisa": 2200})
	client.AssertDatabaseHas("order_items", db.Values{"order_id": order.ID, "upload_id": photo.ID, "color_mode": "COLOR", "sides": "DOUBLE", "subtotal_paisa": 800})
	client.AssertDatabaseHas("uploads", db.Values{"id": doc.ID, "order_id": order.ID})
	client.AssertDatabaseHas("uploads", db.Values{"id": photo.ID, "order_id": order.ID})
}

func TestTheReceiptShowsTheOrder(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	order := placeOrder(t, client, shop, pdfFile("cv.pdf", 2))

	client.Get("/orders/"+order.ID.String()).
		AssertOK().
		AssertInertia("Orders/Show").
		AssertProp("order.code", order.Code).
		AssertProp("order.total_paisa", 400).
		AssertProp("order.shop.slug", shop.Slug).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("order.items", 1).
				Equals("order.items.0.upload.original_name", "cv.pdf").
				Equals("order.items.0.page_count", 2).
				Missing("order.items.0.upload.path")
		})
}

func TestAnUnknownReceiptIsNotFound(t *testing.T) {
	client := newClient(t)

	client.Get("/orders/" + uuid.New().String()).AssertNotFound()
}

func TestUniformModeAppliesTheFirstFilesSettingsToEveryFile(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("report.pdf", 3))
	photo := upload(t, client, shop, photoFile("photo.png"))

	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", orderBody("UNIFORM", []item{
		{UploadID: doc.ID, Copies: 2, ColorMode: "BW", Sides: "DOUBLE", Binding: "SPIRAL"},
		{UploadID: photo.ID, Copies: 9, ColorMode: "COLOR", Sides: "SINGLE", Binding: "HARD"},
	}, nil)).AssertRedirectContains("/orders/")

	order := latestOrder(t, client, shop)
	// report: 3 x 2 x 150 + 4000 x 2 = 8900; photo with the same settings: 1 x 2 x 150 + 4000 x 2 = 8300
	if order.TotalPaisa != 17200 {
		t.Errorf("total is %d paisa, want 17200", order.TotalPaisa)
	}
	client.AssertDatabaseHas("order_items", db.Values{
		"order_id": order.ID, "upload_id": photo.ID, "copies": 2, "color_mode": "BW", "sides": "DOUBLE", "binding": "SPIRAL", "subtotal_paisa": 8300,
	})
}

func TestCollagePhotosAreChargedPerSheet(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	photos := make([]uuid.UUID, 13)
	for i := range photos {
		photos[i] = upload(t, client, shop, photoFile("photo.png")).ID
	}

	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", nil, photos)).
		AssertRedirectContains("/orders/")

	order := latestOrder(t, client, shop)
	// 13 photos need 2 sheets, each A4 colour single (1000) + sheet fee (2000).
	if order.CollageSheets != 2 || order.CollagePaisa != 6000 || order.TotalPaisa != 6000 {
		t.Errorf("collage is %d sheets for %d paisa, total %d; want 2 sheets, 6000, 6000", order.CollageSheets, order.CollagePaisa, order.TotalPaisa)
	}
	if len(order.Items) != 13 {
		t.Errorf("order has %d items, want 13 collage photos", len(order.Items))
	}
	for _, line := range order.Items {
		if line.Kind != models.CollagePhoto {
			t.Errorf("item %d is a %s, want collage_photo", line.ID, line.Kind)
		}
	}
}

func TestOrderTotalsAddDocumentsAndCollage(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("notes.pdf", 4))
	photo := upload(t, client, shop, photoFile("photo.png"))

	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", []item{
		{UploadID: doc.ID, Copies: 1, ColorMode: "COLOR", Sides: "SINGLE", Binding: "NONE"}, // 4 x 1000
	}, []uuid.UUID{photo.ID})).AssertRedirectContains("/orders/") // 1 sheet x (1000 + 2000)

	if order := latestOrder(t, client, shop); order.TotalPaisa != 7000 {
		t.Errorf("total is %d paisa, want 7000", order.TotalPaisa)
	}
}

func TestAnOrderNeedsAtLeastOneFile(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", nil, nil)).
		AssertUnprocessable().
		AssertInvalid("items")

	client.AssertDatabaseEmpty("orders")
}

func TestAnOrderIsValidated(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.PostJSON("/s/"+shop.Slug+"/orders", map[string]any{
		"customer_name":  "",
		"customer_phone": "call me maybe",
		"paper_size":     "A5",
		"mode":           "SOMETIMES",
		"items":          []item{{UploadID: uuid.New(), Copies: 0, ColorMode: "SEPIA", Sides: "SINGLE", Binding: "NONE"}},
	}).
		AssertUnprocessable().
		AssertInvalid("customer_name", "customer_phone", "paper_size", "mode", "items.0.copies", "items.0.color_mode")

	client.AssertDatabaseEmpty("orders")
}

func TestAFileCanOnlyBeOrderedOnce(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("notes.pdf", 1))
	body := orderBody("PER_FILE", []item{{UploadID: doc.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"}}, nil)

	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", body).AssertRedirectContains("/orders/")
	client.PostJSON("/s/"+shop.Slug+"/orders", body).
		AssertUnprocessable().
		AssertInvalidMessage("items", "no longer available")

	client.AssertDatabaseCount("orders", 1)
}

func TestAFileFromAnotherShopCantBeOrdered(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	doc := upload(t, client, other, pdfFile("notes.pdf", 1))

	client.PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", []item{
		{UploadID: doc.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"},
	}, nil)).
		AssertUnprocessable().
		AssertInvalid("items")

	client.AssertDatabaseEmpty("orders")
	client.AssertDatabaseHas("uploads", db.Values{"id": doc.ID, "order_id": nil})
}

func TestACollageOnlyTakesPhotos(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("notes.pdf", 1))

	client.PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", nil, []uuid.UUID{doc.ID})).
		AssertUnprocessable().
		AssertInvalid("items")

	client.AssertDatabaseEmpty("orders")
}

func TestAClosedShopRejectsOrders(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	doc := upload(t, client, shop, pdfFile("notes.pdf", 1))

	if _, err := model.Query[models.Shop]().WhereEq("id", shop.ID).Update(client.Context(), db.Values{"accepting_orders": false}); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", []item{
		{UploadID: doc.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"},
	}, nil)).
		AssertUnprocessable().
		AssertInvalid("shop")

	client.AssertDatabaseEmpty("orders")
}

func TestOrderingAPriceTheShopDoesntOfferIsRejected(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := ownerOf(client, shop)
	body := settingsBody() // offers A4 BW/COLOR single-sided and stapling only
	body["accepting_orders"] = true
	client.ActingAs(&user).WithoutRedirects().PutJSON("/staff/settings", body).AssertValid()
	doc := upload(t, client, shop, pdfFile("notes.pdf", 2))

	client.PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", []item{
		{UploadID: doc.ID, Copies: 1, ColorMode: "BW", Sides: "DOUBLE", Binding: "SPIRAL"},
	}, nil)).
		AssertUnprocessable().
		AssertInvalid("items")

	client.AssertDatabaseEmpty("orders")
}
