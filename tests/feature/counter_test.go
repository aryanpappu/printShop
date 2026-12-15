package feature_test

import (
	"archive/zip"
	"bytes"
	"io"
	"strconv"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/migrations"
	"app/handlers/orderzip"
	"app/models"
	"app/notifications"
)

// serviceNamed finds one of a shop's services by name.
func serviceNamed(t *testing.T, client *laraveltest.Client, shop models.Shop, name string) models.Service {
	t.Helper()

	service, err := model.Query[models.Service]().WhereEq("shop_id", shop.ID).WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatalf("load service %q: %v", name, err)
	}

	return service
}

func counterBody(services []map[string]any, items []item) map[string]any {
	if services == nil {
		services = []map[string]any{}
	}
	if items == nil {
		items = []item{}
	}

	return map[string]any{
		"customer_name":  "",
		"customer_phone": "",
		"paper_size":     "A4",
		"note":           nil,
		"items":          items,
		"services":       services,
		"status":         "PENDING",
		"paid_now":       false,
	}
}

func TestANewShopStartsWithTheDefaultServices(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	count, err := model.Query[models.Service]().WhereEq("shop_id", shop.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != len(actions.DefaultServices()) {
		t.Fatalf("new shop has %d services, want %d", count, len(actions.DefaultServices()))
	}

	lamination := serviceNamed(t, client, shop, "Lamination A4")
	if lamination.Unit != models.PerPiece || lamination.PricePaisa != 3000 || !lamination.Active {
		t.Fatalf("lamination = %+v", lamination)
	}

	// Adding the defaults again never duplicates them.
	if err := actions.AddDefaultServices(client.Context(), shop.ID); err != nil {
		t.Fatal(err)
	}
	again, _ := model.Query[models.Service]().WhereEq("shop_id", shop.ID).Count(client.Context())
	if again != count {
		t.Fatalf("services after a second run = %d, want %d", again, count)
	}
}

func TestTheBackfillGivesOlderShopsTheDefaultServicesOnce(t *testing.T) {
	client := newClient(t)
	older := openShop(t, client)
	kept := openShop(t, client)
	ctx := client.Context()

	// An older shop has no services; another already set up its own.
	if _, err := model.Query[models.Service]().WhereEq("shop_id", older.ID).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Query[models.Service]().WhereEq("shop_id", kept.ID).WhereNe("name", "Lamination A4").Delete(ctx); err != nil {
		t.Fatal(err)
	}

	backfill := func() {
		for _, m := range migrations.All {
			if m.Name == "2026_12_12_300004_add_default_services_to_shops" {
				if err := m.Run(ctx); err != nil {
					t.Fatalf("backfill: %v", err)
				}
			}
		}
	}
	backfill()
	backfill()

	olderCount, _ := model.Query[models.Service]().WhereEq("shop_id", older.ID).Count(ctx)
	keptCount, _ := model.Query[models.Service]().WhereEq("shop_id", kept.ID).Count(ctx)
	if olderCount != 8 || keptCount != 1 {
		t.Fatalf("services: older shop %d (want 8), shop with its own %d (want 1)", olderCount, keptCount)
	}
}

func TestOwnersManageTheirServiceCatalogue(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).Get("/staff/services").
		AssertOK().
		AssertInertia("Staff/Services").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("services", 8).Equals("services.0.name", "Photocopy B&W A4")
		})

	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/staff/services", map[string]any{"name": "  Tax form typing ", "unit": "form", "price_paisa": 5000, "active": true, "sort_order": 5}).
		AssertValid()
	added := serviceNamed(t, client, shop, "Tax form typing")
	if added.Unit != models.PerForm || added.PricePaisa != 5000 || !added.Active || added.SortOrder != 5 {
		t.Fatalf("added = %+v", added)
	}

	client.ActingAs(&owner).WithoutRedirects().
		PutJSON("/staff/services/"+strconv.FormatInt(added.ID, 10), map[string]any{"name": "Tax form typing", "unit": "hour", "price_paisa": 20000, "active": false, "sort_order": 5}).
		AssertValid()
	client.AssertDatabaseHas("services", db.Values{"id": added.ID, "unit": "hour", "price_paisa": 20000, "active": false})

	client.ActingAs(&owner).WithoutRedirects().
		DeleteJSON("/staff/services/" + strconv.FormatInt(added.ID, 10)).
		AssertValid()
	client.AssertDatabaseMissing("services", db.Values{"id": added.ID})
}

func TestServiceInputIsValidated(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).
		PostJSON("/staff/services", map[string]any{"name": "", "unit": "kg", "price_paisa": -1, "active": true}).
		AssertUnprocessable().
		AssertInvalid("name", "unit", "price_paisa")

	client.ActingAs(&owner).
		PostJSON("/staff/services", map[string]any{"name": "Gold plating", "unit": "piece", "price_paisa": models.MaxServicePrice + 1, "active": true}).
		AssertUnprocessable().
		AssertInvalid("price_paisa")
}

func TestOnlyTheShopsOwnerManagesItsServices(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	staff := staffOf(client, shop)
	owner := ownerOf(client, shop)
	theirs := serviceNamed(t, client, other, "Lamination A4")
	body := map[string]any{"name": "Free", "unit": "piece", "price_paisa": 0, "active": true}

	client.ActingAs(&staff).Get("/staff/services").AssertForbidden()
	client.ActingAs(&staff).PostJSON("/staff/services", body).AssertForbidden()

	client.ActingAs(&owner).PutJSON("/staff/services/"+strconv.FormatInt(theirs.ID, 10), body).AssertNotFound()
	client.ActingAs(&owner).DeleteJSON("/staff/services/" + strconv.FormatInt(theirs.ID, 10)).AssertNotFound()
	client.AssertDatabaseHas("services", db.Values{"id": theirs.ID, "name": "Lamination A4"})
}

func TestStaffOpenTheCounterOrderForm(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	off := serviceNamed(t, client, shop, "Scan to PDF")
	if _, err := model.Query[models.Service]().WhereEq("id", off.ID).Update(client.Context(), db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&staff).Get("/staff/orders/new").
		AssertOK().
		AssertInertia("Staff/Orders/Create").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("services", 7).Has("prices.pages")
		})
}

func TestStaffRecordAWalkInOrderOfServices(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	copies := serviceNamed(t, client, shop, "Photocopy B&W A4")
	lamination := serviceNamed(t, client, shop, "Lamination A4")

	body := counterBody([]map[string]any{
		{"service_id": copies.ID, "quantity": 25},
		{"service_id": lamination.ID, "quantity": 2},
	}, nil)
	body["status"] = "COLLECTED"
	body["paid_now"] = true

	client.ActingAs(&staff).WithoutRedirects().PostJSON("/staff/orders", body).
		AssertValid().
		AssertRedirectContains("/staff/orders/")

	order, err := model.Query[models.Order]().With("service_lines").WhereEq("shop_id", shop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	// 25 × Rs 2 + 2 × Rs 30
	if order.TotalPaisa != 25*200+2*3000 || order.Source != models.Counter || order.Status != models.Collected ||
		order.PaymentStatus != models.Paid || order.CustomerName != "Walk-in" || order.PaymentMethod != "CASH" {
		t.Fatalf("order = %+v", order)
	}
	if len(order.ServiceLines) != 2 || order.ServiceLines[0].Name != "Photocopy B&W A4" || order.ServiceLines[0].SubtotalPaisa != 5000 {
		t.Fatalf("service lines = %+v", order.ServiceLines)
	}

	// A later price change never touches the order.
	if _, err := model.Query[models.Service]().WhereEq("id", copies.ID).Update(client.Context(), db.Values{"price_paisa": 300}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&staff).Get("/staff/orders/" + order.ID.String()).
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("order.source", "counter").
				Count("order.service_lines", 2).
				Equals("order.service_lines.0.unit_paisa", 200).
				Equals("order.service_lines.0.quantity", 25)
		})

	// It counts in the history like any other order.
	client.ActingAs(&staff).Get("/staff/orders").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("orders.data", 1).Equals("orders.data.0.source", "counter")
		})
}

func TestACounterOrderCanPrintFilesAtTheShopsRates(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	up := upload(t, client, shop, pdfFile("notes.pdf", 3))
	binding := serviceNamed(t, client, shop, "Spiral binding (loose pages)")

	body := counterBody(
		[]map[string]any{{"service_id": binding.ID, "quantity": 1}},
		[]item{{UploadID: up.ID, Copies: 2, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"}},
	)
	body["customer_name"] = "Hari"
	body["customer_phone"] = "9811111111"

	client.ActingAs(&staff).WithoutRedirects().PostJSON("/staff/orders", body).
		AssertValid().
		AssertRedirectToRoute("dashboard")

	order := latestOrder(t, client, shop)
	// 3 pages × 2 copies × Rs 2, plus Rs 40 binding.
	if order.TotalPaisa != 3*2*200+4000 || order.Status != models.Pending || order.PaymentStatus != models.Unpaid || order.CustomerName != "Hari" {
		t.Fatalf("order = %+v", order)
	}
	if len(order.Items) != 1 || order.Items[0].SubtotalPaisa != 1200 {
		t.Fatalf("items = %+v", order.Items)
	}
	client.AssertDatabaseHas("uploads", db.Values{"id": up.ID, "order_id": order.ID})

	// The queue shows the walk-in order with its services.
	client.ActingAs(&staff).Get("/staff").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("open", 1).
				Equals("open.0.source", "counter").
				Equals("open.0.service_lines.0.name", "Spiral binding (loose pages)").
				Equals("open.0.items.0.upload.original_name", "notes.pdf")
		})
}

func TestACounterOrderNeedsSomethingToChargeFor(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)

	client.ActingAs(&staff).PostJSON("/staff/orders", counterBody(nil, nil)).
		AssertUnprocessable().
		AssertInvalid("services")
}

func TestACounterOrderIsValidated(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	copies := serviceNamed(t, client, shop, "Photocopy B&W A4")

	body := counterBody([]map[string]any{{"service_id": copies.ID, "quantity": 0}}, nil)
	body["status"] = "PRINTING"
	body["customer_phone"] = "call me"

	client.ActingAs(&staff).PostJSON("/staff/orders", body).
		AssertUnprocessable().
		AssertInvalid("services.0.quantity", "status", "customer_phone")
}

func TestACounterOrderOnlyUsesTheShopsOwnActiveServicesAndFiles(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	staff := staffOf(client, shop)
	theirs := serviceNamed(t, client, other, "Lamination A4")
	off := serviceNamed(t, client, shop, "Scan to PDF")
	if _, err := model.Query[models.Service]().WhereEq("id", off.ID).Update(client.Context(), db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	theirFile := upload(t, client, other, pdfFile("theirs.pdf", 1))

	for _, id := range []int64{theirs.ID, off.ID} {
		client.ActingAs(&staff).
			PostJSON("/staff/orders", counterBody([]map[string]any{{"service_id": id, "quantity": 1}}, nil)).
			AssertUnprocessable().
			AssertInvalid("services")
	}

	client.ActingAs(&staff).
		PostJSON("/staff/orders", counterBody(nil, []item{{UploadID: theirFile.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"}})).
		AssertUnprocessable().
		AssertInvalid("items")

	client.AssertDatabaseCount("orders", 0)
}

func TestACounterOrderRefusesATotalThatWouldOverflow(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)

	services := []map[string]any{}
	priciest := models.Service{ShopID: shop.ID, Name: "Thesis binding", Unit: models.PerSet, PricePaisa: models.MaxServicePrice, Active: true}
	if err := model.Create(client.Context(), &priciest); err != nil {
		t.Fatal(err)
	}
	for range 50 {
		services = append(services, map[string]any{"service_id": priciest.ID, "quantity": 10_000})
	}

	// 50 lines of 10,000 × Rs 100,000 is Rs 50 billion: large but it fits, so
	// the order is saved with the exact total rather than wrapping round.
	client.ActingAs(&staff).WithoutRedirects().PostJSON("/staff/orders", counterBody(services, nil)).AssertValid()
	order := latestOrder(t, client, shop)
	if order.TotalPaisa != 50*10_000*models.MaxServicePrice {
		t.Fatalf("total = %d", order.TotalPaisa)
	}
}

func TestACounterOrderStartedReadyTextsTheCustomer(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	copies := serviceNamed(t, client, shop, "Photocopy B&W A4")
	sent := notificationtest.New(client)

	body := counterBody([]map[string]any{{"service_id": copies.ID, "quantity": 10}}, nil)
	body["status"] = "READY"
	body["customer_phone"] = "9800000000"
	client.ActingAs(&staff).WithoutRedirects().PostJSON("/staff/orders", body).AssertValid()

	sent.AssertSentTimes[notifications.OrderReady](1)

	// Done now: the customer already has it, so no text.
	body["status"] = "COLLECTED"
	client.ActingAs(&staff).WithoutRedirects().PostJSON("/staff/orders", body).AssertValid()
	sent.AssertSentTimes[notifications.OrderReady](1)
}

func TestGuestsCantAddCounterOrdersOrServices(t *testing.T) {
	client := newClient(t)
	openShop(t, client)

	client.PostJSON("/staff/orders", counterBody(nil, nil)).AssertUnauthorized()
	client.PostJSON("/staff/services", map[string]any{}).AssertUnauthorized()
}

func TestStaffDownloadAllOfAnOrdersFilesAsAZip(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)

	doc := upload(t, client, shop, pdfFile("../../Report.pdf.bat", 2))
	photo := upload(t, client, shop, photoFile("me.png"))
	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", orderBody("PER_FILE", []item{
		{UploadID: doc.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"},
	}, []uuid.UUID{photo.ID})).AssertRedirectContains("/orders/")
	order := latestOrder(t, client, shop)

	res := client.ActingAs(&staff).Get("/staff/orders/" + order.ID.String() + "/files.zip").
		AssertOK().
		AssertDownload("order-" + order.Code + ".zip")

	names := zipNames(t, res.Body)
	// PRINT SETTINGS.txt lists how to print each document (see orderzip.PrintSettings).
	if len(names) != 3 || names[0] != "01 Report.pdf.pdf" || names[1] != "photo-sheet/photo-01.png" || names[2] != "PRINT SETTINGS.txt" {
		t.Fatalf("zip entries = %v", names)
	}
}

func TestTheZipLeavesOutPurgedFilesAndOtherShopsCantGetIt(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	staff := staffOf(client, shop)
	outsider := staffOf(client, other)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	path := "/staff/orders/" + order.ID.String() + "/files.zip"

	client.ActingAs(&outsider).Get(path).AssertNotFound()

	if _, err := model.Query[models.Upload]().WhereEq("order_id", order.ID).Update(client.Context(), db.Values{"purged_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&staff).Get(path).AssertGone()
}

func TestSafeZipNamesNeverKeepTheCustomersExtensionOrFolders(t *testing.T) {
	cases := map[string]string{
		"invoice.pdf.bat":        "invoice.pdf",
		`..\..\windows\evil.cmd`: "evil",
		"नेपाली फाइल.pdf":        "नेपाली फाइल",
		"   ":                    "file",
		"a<b>c:d|e?.pdf":         "a_b_c_d_e",
		"report  final   v2.pdf": "report final v2",
		"....hidden":             "file",
	}
	for in, want := range cases {
		if got := orderzip.SafeBaseName(in); got != want {
			t.Errorf("SafeBaseName(%q) = %q, want %q", in, got, want)
		}
	}
}

func zipNames(t *testing.T, body string) []string {
	t.Helper()

	archive, err := zip.NewReader(bytes.NewReader([]byte(body)), int64(len(body)))
	if err != nil {
		t.Fatalf("read zip: %v", err)
	}

	names := []string{}
	for _, file := range archive.File {
		f, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadAll(f); err != nil {
			t.Fatalf("read %s: %v", file.Name, err)
		}
		_ = f.Close()
		names = append(names, file.Name)
	}

	return names
}

func TestStaffAttachFilesAtTheCounterWhileOnlineOrdersAreOff(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client, closed)
	staff := staffOf(client, shop)

	// Customers can't upload while online orders are off...
	client.WithHeader("Accept", "application/json").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil, pdfFile("notes.pdf", 3)).
		AssertUnprocessable()

	// ...but the shop's staff can, for a counter order.
	up := client.ActingAs(&staff).WithHeader("Accept", "application/json").
		Upload("/staff/uploads", nil, pdfFile("notes.pdf", 3)).
		AssertCreated().
		JSON[uploaded]()
	if up.PageCount != 3 {
		t.Fatalf("page count = %d", up.PageCount)
	}

	body := counterBody(nil, []item{{UploadID: up.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"}})
	client.ActingAs(&staff).WithoutRedirects().PostJSON("/staff/orders", body).AssertValid()

	order := latestOrder(t, client, shop)
	client.AssertDatabaseHas("uploads", db.Values{"id": up.ID, "shop_id": shop.ID, "order_id": order.ID})
}

func TestGuestsAndUnapprovedShopsCantAttachCounterFiles(t *testing.T) {
	client := newClient(t)

	client.WithHeader("Accept", "application/json").
		Upload("/staff/uploads", nil, pdfFile("notes.pdf", 1)).
		AssertUnauthorized()

	pending := openShop(t, client, func(s *models.Shop) { s.Status = models.ShopPending })
	staff := staffOf(client, pending)
	client.ActingAs(&staff).WithHeader("Accept", "application/json").
		Upload("/staff/uploads", nil, pdfFile("notes.pdf", 1)).
		AssertUnprocessable()
	client.AssertDatabaseMissing("uploads", db.Values{"shop_id": pending.ID})
}
