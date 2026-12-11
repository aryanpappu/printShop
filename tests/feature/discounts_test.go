package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/support/pricing"
)

// setDiscounts saves a shop's discounts through the settings page.
func setDiscounts(t *testing.T, client *laraveltest.Client, owner models.User, student int, tiers ...[2]int) {
	t.Helper()

	list := []map[string]any{}
	for _, tier := range tiers {
		list = append(list, map[string]any{"min_pages": tier[0], "percent": tier[1]})
	}
	client.ActingAs(&owner).WithoutRedirects().
		PutJSON("/staff/settings/discounts", map[string]any{"student_percent": student, "tiers": list}).
		AssertValid()
}

// orderWithStudent places an order for one upload, asking for the student
// rate or not.
func orderWithStudent(t *testing.T, client *laraveltest.Client, shop models.Shop, pages, copies int, binding string, student bool) models.Order {
	t.Helper()

	up := upload(t, client, shop, pdfFile("notes.pdf", pages))
	body := orderBody("PER_FILE", []item{{UploadID: up.ID, Copies: int64(copies), ColorMode: "BW", Sides: "SINGLE", Binding: binding}}, nil)
	body["student"] = student
	client.WithoutRedirects().PostJSON("/s/"+shop.Slug+"/orders", body).AssertRedirectContains("/orders/")

	return latestOrder(t, client, shop)
}

func TestTheOwnerSetsBulkTiersAndAStudentRate(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	setDiscounts(t, client, owner, 10, [2]int{500, 15}, [2]int{100, 10})

	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "student_discount_percent": 10})
	client.AssertDatabaseHas("discount_tiers", db.Values{"shop_id": shop.ID, "min_pages": 100, "percent": 10})
	client.AssertDatabaseHas("discount_tiers", db.Values{"shop_id": shop.ID, "min_pages": 500, "percent": 15})
	client.AssertDatabaseHas("audit_logs", db.Values{"shop_id": shop.ID, "user_id": owner.ID, "action": "settings.discounts"})

	// The settings and order pages get them, tiers from the fewest pages up.
	client.ActingAs(&owner).Get("/staff/settings").AssertOK().
		AssertProp("prices.discounts.student_percent", 10).
		AssertProp("prices.discounts.tiers.0.min_pages", 100).
		AssertProp("prices.discounts.tiers.1.min_pages", 500)
	client.NewBrowser().Get("/s/"+shop.Slug).AssertOK().AssertProp("prices.discounts.student_percent", 10)

	// Saving again replaces them.
	setDiscounts(t, client, owner, 0)
	client.AssertDatabaseCount("discount_tiers", 0)
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "student_discount_percent": 0})
}

func TestDiscountsAreValidated(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	staff := staffOf(client, shop)

	tier := func(pages, percent int) map[string]any { return map[string]any{"min_pages": pages, "percent": percent} }
	bad := []map[string]any{
		{"student_percent": 95, "tiers": []map[string]any{}},
		{"student_percent": -1, "tiers": []map[string]any{}},
		{"student_percent": 0, "tiers": []map[string]any{tier(1, 10)}},
		{"student_percent": 0, "tiers": []map[string]any{tier(100, 0)}},
		{"student_percent": 0, "tiers": []map[string]any{tier(100, 91)}},
		{"student_percent": 0, "tiers": []map[string]any{tier(100, 10), tier(100, 20)}},
		{"student_percent": 0, "tiers": []map[string]any{tier(10, 1), tier(20, 2), tier(30, 3), tier(40, 4), tier(50, 5), tier(60, 6)}},
	}
	for _, body := range bad {
		client.ActingAs(&owner).PutJSON("/staff/settings/discounts", body).AssertUnprocessable()
	}
	client.AssertDatabaseCount("discount_tiers", 0)

	// Only owners set discounts.
	client.ActingAs(&staff).PutJSON("/staff/settings/discounts", map[string]any{"student_percent": 10, "tiers": []map[string]any{}}).
		AssertForbidden()
}

func TestABulkTierComesOffThePrintingOnly(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	setDiscounts(t, client, owner, 0, [2]int{10, 5}, [2]int{20, 25})

	// 7 pages × 3 copies = 21 pages: the 25% tier. Rs 2 a page is Rs 42 of
	// printing, so Rs 10.50 off; the staples aren't discounted.
	order := orderWithStudent(t, client, shop, 7, 3, "STAPLE", false)

	rates, err := shop.Rates(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	staple := rates.Binding[pricing.Binding("STAPLE")] * 3
	if order.DiscountKind == nil || *order.DiscountKind != pricing.BulkDiscount || order.DiscountPercent != 25 || order.DiscountPaisa != 1050 {
		t.Fatalf("discount = %v %d %d", order.DiscountKind, order.DiscountPercent, order.DiscountPaisa)
	}
	if order.TotalPaisa != 4200+staple-1050 || order.Student {
		t.Fatalf("total = %d, student = %v", order.TotalPaisa, order.Student)
	}

	// Below every tier, nothing comes off.
	small := orderWithStudent(t, client, shop, 3, 1, "NONE", false)
	if small.DiscountKind != nil || small.DiscountPaisa != 0 || small.TotalPaisa != 600 {
		t.Fatalf("small order = %+v", small)
	}
}

func TestTheStudentRateNeverAddsToABulkTier(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	setDiscounts(t, client, owner, 20, [2]int{5, 10}, [2]int{50, 20})

	// The student rate beats the 10% tier: the order is marked for an ID check.
	student := orderWithStudent(t, client, shop, 5, 1, "NONE", true)
	if student.DiscountKind == nil || *student.DiscountKind != pricing.StudentDiscount || student.DiscountPercent != 20 || student.DiscountPaisa != 200 || !student.Student {
		t.Fatalf("student order = %+v", student)
	}
	if student.TotalPaisa != 800 {
		t.Fatalf("student total = %d", student.TotalPaisa)
	}

	// At 50 pages the tier matches the student rate: the tie goes to the
	// tier, which needs no ID.
	tie := orderWithStudent(t, client, shop, 50, 1, "NONE", true)
	if tie.DiscountKind == nil || *tie.DiscountKind != pricing.BulkDiscount || tie.DiscountPercent != 20 || tie.Student {
		t.Fatalf("tie order = %+v", tie)
	}

	// Without the tick, no student rate.
	plain := orderWithStudent(t, client, shop, 2, 1, "NONE", false)
	if plain.DiscountPaisa != 0 || plain.Student {
		t.Fatalf("plain order = %+v", plain)
	}

	// Staff see the flag on the order.
	staff := staffOf(client, shop)
	client.ActingAs(&staff).Get("/staff/orders/"+student.ID.String()).AssertOK().
		AssertProp("order.student", true).
		AssertProp("order.discount_kind", "student").
		AssertProp("order.discount_paisa", 200)
}

func TestAStudentTickDoesNothingWithoutAStudentRate(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	order := orderWithStudent(t, client, shop, 4, 1, "NONE", true)
	if order.Student || order.DiscountPaisa != 0 || order.TotalPaisa != 800 {
		t.Fatalf("order = %+v", order)
	}
}

func TestCounterOrdersGetDiscountsToo(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	staff := staffOf(client, shop)
	setDiscounts(t, client, owner, 50)

	up := upload(t, client, shop, pdfFile("form.pdf", 3))
	lamination := serviceNamed(t, client, shop, "Lamination A4")
	body := counterBody(
		[]map[string]any{{"service_id": lamination.ID, "quantity": 1}},
		[]item{{UploadID: up.ID, Copies: 1, ColorMode: "BW", Sides: "SINGLE", Binding: "NONE"}},
	)
	body["student"] = true
	client.ActingAs(&staff).WithoutRedirects().PostJSON("/staff/orders", body).AssertValid()

	order := latestOrder(t, client, shop)
	// Half of Rs 6 printing comes off; lamination is never discounted.
	if !order.Student || order.DiscountPaisa != 300 || order.TotalPaisa != 600-300+lamination.PricePaisa {
		t.Fatalf("order = %+v", order)
	}

	// Services alone get nothing off.
	services := counterBody([]map[string]any{{"service_id": lamination.ID, "quantity": 2}}, nil)
	services["student"] = true
	client.ActingAs(&staff).WithoutRedirects().PostJSON("/staff/orders", services).AssertValid()
	only, err := model.Query[models.Order]().WhereEq("shop_id", shop.ID).Latest("created_at").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if only.Student || only.DiscountPaisa != 0 || only.TotalPaisa != 2*lamination.PricePaisa {
		t.Fatalf("services-only order = %+v", only)
	}
}

func TestReportsCountDiscountsAndStudentOrders(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	setDiscounts(t, client, owner, 20)
	orderWithStudent(t, client, shop, 5, 1, "NONE", true)

	client.ActingAs(&owner).Get("/staff/reports").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("report.insights.discount_paisa", 200).
				Equals("report.insights.student_orders", 1).
				Equals("report.insights.online", 1).
				Etc()
		})
}
