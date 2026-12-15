package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Opening hours, closures and the map link (N14, U9).

func week(open map[int][2]string) []map[string]any {
	days := []map[string]any{}
	for weekday := range 7 {
		hours, ok := open[weekday]
		day := map[string]any{"weekday": weekday, "open": ok, "opens": "09:00", "closes": "19:00"}
		if ok {
			day["opens"], day["closes"] = hours[0], hours[1]
		}
		days = append(days, day)
	}

	return days
}

func everyDay(opens, closes string) map[int][2]string {
	open := map[int][2]string{}
	for d := range 7 {
		open[d] = [2]string{opens, closes}
	}

	return open
}

func TestOwnersSetTheShopsOpeningHours(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).Get("/staff/settings/hours").
		AssertOK().
		AssertJSONCount("days", 7).
		AssertJSONPath("days.0.open", false).
		AssertJSONPath("status.configured", false).
		AssertJSONPath("pp_set_paisa", 15000)

	open := map[int][2]string{0: {"09:00", "19:00"}, 1: {"09:30", "18:00"}}
	client.ActingAs(&owner).PutJSON("/staff/settings/hours", map[string]any{
		"days": week(open), "map_url": " https://maps.app.goo.gl/AbCdEf123 ",
	}).AssertOK().
		AssertJSONPath("days.0.open", true).
		AssertJSONPath("days.1.opens", "09:30").
		AssertJSONPath("days.2.open", false).
		AssertJSONPath("map_url", "https://maps.app.goo.gl/AbCdEf123").
		AssertJSONPath("status.configured", true)

	client.AssertDatabaseHas("shop_hours", db.Values{"shop_id": shop.ID, "weekday": 1, "opens_minute": 570, "closes_minute": 1080})
	client.AssertDatabaseCount("shop_hours", 2)
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "map_url": "https://maps.app.goo.gl/AbCdEf123"})

	// Saving again replaces the week.
	client.ActingAs(&owner).PutJSON("/staff/settings/hours", map[string]any{"days": week(nil), "map_url": ""}).AssertOK()
	client.AssertDatabaseCount("shop_hours", 0)
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "map_url": nil})
}

func TestOpeningHoursAreValidated(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).PutJSON("/staff/settings/hours", map[string]any{
		"days": week(map[int][2]string{3: {"18:00", "09:00"}}),
	}).AssertUnprocessable().AssertInvalid("days.3.closes")

	client.ActingAs(&owner).PutJSON("/staff/settings/hours", map[string]any{
		"days": week(map[int][2]string{3: {"9am", "19:00"}}),
	}).AssertUnprocessable().AssertInvalid("days.3.opens")

	client.ActingAs(&owner).PutJSON("/staff/settings/hours", map[string]any{"days": week(nil)[:5]}).
		AssertUnprocessable().AssertInvalid("days")

	for _, link := range []string{
		"http://maps.app.goo.gl/x",
		"https://evil.example/maps",
		"https://goo.gl/xyz",
		"https://maps.app.goo.gl.evil.example/x",
		"https://user@maps.google.com/x",
		"javascript:alert(1)",
	} {
		client.ActingAs(&owner).PutJSON("/staff/settings/hours", map[string]any{"days": week(nil), "map_url": link}).
			AssertUnprocessable().AssertInvalid("map_url")
	}
	for _, link := range []string{
		"https://www.google.com/maps/place/Chhapo",
		"https://maps.google.com/?q=27.7,85.3",
		"https://goo.gl/maps/abc",
	} {
		client.ActingAs(&owner).PutJSON("/staff/settings/hours", map[string]any{"days": week(nil), "map_url": link}).AssertOK()
	}
	client.AssertDatabaseCount("shop_hours", 0)
}

func TestOnlyTheOwnerManagesHours(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	other := openShop(t, client)
	otherOwner := ownerOf(client, other)
	owner := ownerOf(client, shop)

	client.ActingAs(&staff).Get("/staff/settings/hours").AssertForbidden()
	client.ActingAs(&staff).PutJSON("/staff/settings/hours", map[string]any{"days": week(nil)}).AssertForbidden()
	client.ActingAs(&staff).PostJSON("/staff/settings/closures", map[string]any{"starts_on": "2027-01-01", "ends_on": "2027-01-01"}).AssertForbidden()
	client.ActingAs(&staff).PutJSON("/staff/settings/pp-photos", map[string]any{"pp_set_paisa": 100}).AssertForbidden()
	client.GetJSON("/staff/settings/hours").AssertUnauthorized()

	// A closure of another shop can't be removed.
	client.TravelTo(time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC))
	client.ActingAs(&owner).PostJSON("/staff/settings/closures", map[string]any{"starts_on": "2026-12-24", "ends_on": "2026-12-25"}).AssertOK()
	closure, err := model.Query[models.ShopClosure]().WhereEq("shop_id", shop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&otherOwner).DeleteJSON("/staff/settings/closures/" + strconv.FormatInt(closure.ID, 10)).AssertNotFound()
	client.AssertDatabaseHas("shop_closures", db.Values{"id": closure.ID})
}

func TestOwnersPlanClosuresSuchAsDashain(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	// 1 October 2026, 10:00 in Kathmandu.
	client.TravelTo(time.Date(2026, 10, 1, 4, 15, 0, 0, time.UTC))

	client.ActingAs(&owner).PostJSON("/staff/settings/closures", map[string]any{
		"starts_on": "2026-10-20", "ends_on": "2026-10-24", "note": " Dashain ",
	}).AssertOK().
		AssertJSONCount("closures", 1).
		AssertJSONPath("closures.0.note", "Dashain").
		AssertJSONPath("closures.0.starts_on", "2026-10-20")

	cases := []struct {
		body  map[string]any
		field string
	}{
		{map[string]any{"starts_on": "2026-10-24", "ends_on": "2026-10-20"}, "ends_on"},
		{map[string]any{"starts_on": "2026-09-01", "ends_on": "2026-09-02"}, "ends_on"},
		{map[string]any{"starts_on": "2026-10-01", "ends_on": "2027-03-01"}, "ends_on"},
		{map[string]any{"starts_on": "2029-01-01", "ends_on": "2029-01-02"}, "starts_on"},
		{map[string]any{"starts_on": "20 Oct", "ends_on": "2026-10-24"}, "starts_on"},
		{map[string]any{"ends_on": "2026-10-24"}, "starts_on"},
	}
	for _, tc := range cases {
		client.ActingAs(&owner).PostJSON("/staff/settings/closures", tc.body).AssertUnprocessable().AssertInvalid(tc.field)
	}
	client.AssertDatabaseCount("shop_closures", 1)

	closure, err := model.Query[models.ShopClosure]().WhereEq("shop_id", shop.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).DeleteJSON("/staff/settings/closures/"+strconv.FormatInt(closure.ID, 10)).
		AssertOK().AssertJSONCount("closures", 0)
}

func TestCustomersSeeWhetherTheShopIsOpen(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	// The holiday below must still be in the future when it's added.
	client.TravelTo(time.Date(2026, 12, 13, 6, 15, 0, 0, time.UTC))
	client.ActingAs(&owner).PutJSON("/staff/settings/hours", map[string]any{
		"days": week(map[int][2]string{0: {"09:00", "19:00"}, 1: {"09:00", "19:00"}}), "map_url": "https://maps.app.goo.gl/Shop1",
	}).AssertOK()
	client.ActingAs(&owner).PostJSON("/staff/settings/closures", map[string]any{
		"starts_on": "2026-12-14", "ends_on": "2026-12-14", "note": "Holiday",
	}).AssertOK()

	// Sunday 13 December 2026, 12:00 in Kathmandu: open.
	client.TravelTo(time.Date(2026, 12, 13, 6, 15, 0, 0, time.UTC))
	client.Get("/s/"+shop.Slug).
		AssertOK().
		AssertProp("shop_hours.status.open_now", true).
		AssertProp("shop_hours.status.closes_at", "19:00").
		AssertProp("shop_hours.map_url", "https://maps.app.goo.gl/Shop1")

	// 20:00 the same day: closed, and Monday the 14th is a holiday, so it
	// next opens on Sunday the 20th. Ordering still works.
	client.TravelTo(time.Date(2026, 12, 13, 14, 15, 0, 0, time.UTC))
	client.Get("/s/"+shop.Slug).
		AssertOK().
		AssertProp("shop_hours.status.open_now", false).
		AssertProp("shop_hours.status.next_open.date", "2026-12-20").
		AssertProp("shop_hours.status.next_open.weekday", "Sunday").
		AssertProp("shop_hours.status.next_open.time", "09:00").
		AssertProp("shop_hours.closures.0.note", "Holiday")

	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	client.Get("/orders/"+order.ID.String()).
		AssertOK().
		AssertProp("shop_hours.week.0.weekday", "Sunday").
		AssertProp("shop_hours.week.0.opens", "09:00").
		AssertProp("shop_hours.week.2.closed", true).
		AssertProp("shop_hours.map_url", "https://maps.app.goo.gl/Shop1")
}

func TestOwnersSetThePassportPhotoPrice(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).PutJSON("/staff/settings/pp-photos", map[string]any{"pp_set_paisa": 20000}).
		AssertOK().AssertJSONPath("pp_set_paisa", 20000)
	client.ActingAs(&owner).PutJSON("/staff/settings/pp-photos", map[string]any{"pp_set_paisa": 2_000_000}).
		AssertUnprocessable().AssertInvalid("pp_set_paisa")
	client.ActingAs(&owner).PutJSON("/staff/settings/pp-photos", map[string]any{"pp_set_paisa": nil}).
		AssertOK().AssertJSONPath("pp_set_paisa", nil)
	client.AssertDatabaseHas("shops", db.Values{"id": shop.ID, "pp_set_paisa": nil})
}
