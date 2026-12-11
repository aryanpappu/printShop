package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func auditRows(t *testing.T, client *laraveltest.Client, action string) []models.AuditLog {
	t.Helper()

	rows, err := model.Query[models.AuditLog]().WhereEq("action", action).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return rows
}

func TestOrderChangesAreRecordedWithoutTheCustomersDetails(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&staff).WithIP("203.0.113.77").WithoutRedirects().
		PatchJSON("/staff/orders/"+order.ID.String(), map[string]any{"status": "PRINTING", "payment_status": "PAID"})

	status := auditRows(t, client, "order.status")
	payment := auditRows(t, client, "order.payment")
	if len(status) != 1 || len(payment) != 1 {
		t.Fatalf("status rows = %d, payment rows = %d", len(status), len(payment))
	}
	entry := status[0]
	if entry.ShopID == nil || *entry.ShopID != shop.ID || entry.UserID == nil || *entry.UserID != staff.ID ||
		entry.SubjectID == nil || *entry.SubjectID != order.ID.String() {
		t.Fatalf("entry = %+v", entry)
	}
	if entry.Details == nil || entry.Details.V["from"] != "PENDING" || entry.Details.V["to"] != "PRINTING" || entry.Details.V["code"] != order.Code {
		t.Fatalf("details = %+v", entry.Details)
	}
	// The address is cut to its network.
	if entry.IP == nil || *entry.IP != "203.0.113.0" {
		t.Fatalf("ip = %v", entry.IP)
	}

	// Placing the order online recorded nothing, and nothing anywhere holds
	// the customer's phone.
	count, err := db.Table("audit_logs").WhereLike("details", "%"+order.CustomerPhone+"%", true).Count(client.Context())
	if err != nil || count != 0 {
		t.Fatalf("entries with the phone = %d, %v", count, err)
	}
}

func TestSignInsAndFailedSignInsAreRecorded(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	staff := staffOf(client, shop)

	client.WithIP("2001:db8:1234:5678::1").From("/login").
		Post("/login", url.Values{"email": {staff.Email}, "password": {"wrong"}}).AssertRedirectBackWithErrors("email")
	client.From("/login").
		Post("/login", url.Values{"email": {"nobody@example.com"}, "password": {"wrong"}}).AssertRedirectBackWithErrors("email")
	client.WithoutRedirects().Post("/login", url.Values{"email": {staff.Email}, "password": {"password"}}).AssertAuthenticatedAs(&staff)

	failed := auditRows(t, client, "auth.login_failed")
	if len(failed) != 2 {
		t.Fatalf("failed sign-ins = %d", len(failed))
	}
	if failed[0].UserID == nil || *failed[0].UserID != staff.ID || failed[0].ShopID == nil || *failed[0].ShopID != shop.ID {
		t.Fatalf("first failure = %+v", failed[0])
	}
	if failed[0].IP == nil || *failed[0].IP != "2001:db8:1234::" {
		t.Fatalf("ipv6 = %v", failed[0].IP)
	}
	if failed[1].UserID != nil || failed[1].ShopID != nil {
		t.Fatalf("unknown email failure = %+v", failed[1])
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "auth.login", "user_id": staff.ID, "shop_id": shop.ID})
}

func TestChangesToTheShopAreRecorded(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).WithoutRedirects().PostJSON("/staff/team", map[string]any{
		"name": "Gita", "email": "gita@example.com", "role": "staff", "password": "starting-pass", "password_confirmation": "starting-pass",
	})
	client.AssertDatabaseHas("audit_logs", db.Values{"shop_id": shop.ID, "user_id": owner.ID, "action": "team.added"})

	client.ActingAs(&owner).WithoutRedirects().PutJSON("/staff/account/password", map[string]any{
		"current_password": "password", "password": "a-new-password", "password_confirmation": "a-new-password",
	}).AssertValid()
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": owner.ID, "action": "account.password"})
}

func TestOwnersReadTheirOwnShopsActivity(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	owner := ownerOf(client, shop)
	staff := staffOf(client, shop)
	otherOwner := ownerOf(client, other)

	setDiscounts(t, client, owner, 10)
	setDiscounts(t, client, otherOwner, 20)
	client.WithoutRedirects().Post("/login", url.Values{"email": {staff.Email}, "password": {"password"}})

	client.ActingAs(&staff).Get("/staff/activity").AssertForbidden()
	client.ActingAs(&owner).Get("/admin/activity").AssertForbidden()

	client.ActingAs(&owner).Get("/staff/activity").AssertOK().
		AssertInertia("Staff/Activity").
		AssertProp("admin", false).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("entries.data", 2).
				Each("entries.data", func(entry *webtest.JSON) {
					entry.Equals("shop_id", shop.ID).Etc()
				}).
				Count("members", 2).
				Etc()
		})

	client.ActingAs(&owner).Get("/staff/activity?group=settings").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("entries.data", 1).
				Equals("entries.data.0.action", "settings.discounts").
				Equals("filters.group", "settings").
				Etc()
		})
	client.ActingAs(&owner).Get("/staff/activity?user=" + strconv.FormatInt(staff.ID, 10)).AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("entries.data", 1).Equals("entries.data.0.action", "auth.login").Etc()
		})
	// An unknown group is ignored, not passed to the query.
	client.ActingAs(&owner).Get("/staff/activity?group=%25").AssertOK().AssertProp("filters.group", "")
	// Asking for another shop's entries changes nothing for an owner.
	client.ActingAs(&owner).Get("/staff/activity?shop=" + strconv.FormatInt(other.ID, 10)).AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("entries.data", 2).Etc()
		})

	admin := platformAdmin(client)
	client.ActingAs(&admin).Get("/admin/activity").AssertOK().
		AssertProp("admin", true).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("entries.data", 3).Count("shops", 2).Etc()
		})
	client.ActingAs(&admin).Get("/admin/activity?shop=" + strconv.FormatInt(other.ID, 10)).AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("entries.data", 1).Equals("entries.data.0.shop_name", other.Name).Etc()
		})
}

func TestOldActivityIsPruned(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{"AUDIT_LOG_DAYS": "30"}))
	client.TravelTo(time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC))
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	setDiscounts(t, client, owner, 10)
	setDiscounts(t, client, owner, 20)

	rows := auditRows(t, client, "settings.discounts")
	if _, err := db.Table("audit_logs").WhereEq("id", rows[0].ID).
		Update(client.Context(), db.Values{"created_at": client.Now().AddDate(0, 0, -31)}); err != nil {
		t.Fatal(err)
	}

	client.Command("audit:prune").AssertSuccessful()
	client.AssertDatabaseMissing("audit_logs", db.Values{"id": rows[0].ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"id": rows[1].ID})
}

func TestTheActivityLogNeverKeepsWholeAddresses(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	client.WithIP("198.51.100.23")
	setDiscounts(t, client, owner, 10)

	ips, err := db.Table("audit_logs").Select("ip").Get[struct{ IP *string }](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) == 0 {
		t.Fatal("nothing was recorded")
	}
	for _, row := range ips {
		if row.IP != nil && strings.HasSuffix(*row.IP, ".23") {
			t.Fatalf("whole address kept: %s", *row.IP)
		}
	}
}
