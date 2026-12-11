// Package activity shows the audit log: a shop's owners see what happened
// in their shop, and platform admins see every shop.
package activity

import (
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/audit"
)

// PerPage is how many entries one page lists.
const PerPage = 50

// DefaultDays is the span shown when no dates are given.
const DefaultDays = 30

// Entry is one row of the activity page.
type Entry struct {
	ID          int64                    `json:"id" db:"id"`
	ShopID      *int64                   `json:"shop_id" db:"shop_id"`
	ShopName    *string                  `json:"shop_name" db:"shop_name"`
	UserID      *int64                   `json:"user_id" db:"user_id"`
	UserName    *string                  `json:"user_name" db:"user_name"`
	Action      string                   `json:"action" db:"action"`
	SubjectType *string                  `json:"subject_type" db:"subject_type"`
	SubjectID   *string                  `json:"subject_id" db:"subject_id"`
	Details     *db.JSON[map[string]any] `json:"details" db:"details"`
	IP          *string                  `json:"ip" db:"ip"`
	CreatedAt   time.Time                `json:"created_at" db:"created_at"`
}

// Member is someone (or, for platform admins, a shop) to filter by.
type Member struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

// Index is the owner's activity page for their own shop.
func Index(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ViewShopActivity)
	if err != nil {
		return web.Fail(err)
	}

	members, err := db.Table("users").Select("id", "name").WhereEq("shop_id", shop.ID).OrderBy("name").Get[Member](r)
	if err != nil {
		return web.Fail(err)
	}

	return render(r, &shop, members, nil)
}

// Admin is the platform admin's activity page across every shop. It may be
// narrowed to one shop with ?shop=ID.
func Admin(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdministerPlatform()); err != nil {
		return web.Fail(err)
	}

	shops, err := db.Table("shops").Select("id", "name").OrderBy("name").Get[Member](r)
	if err != nil {
		return web.Fail(err)
	}

	return render(r, nil, nil, shops)
}

func render(r *web.Request, shop *models.Shop, members, shops []Member) *web.Response {
	query := r.URL.Query()
	span := actions.ParseDateRange(r, query.Get("from"), query.Get("to"), DefaultDays)
	start, end := span.Bounds()

	q := db.Table("audit_logs").
		Select("audit_logs.id", "audit_logs.shop_id", "audit_logs.user_id", "audit_logs.action",
			"audit_logs.subject_type", "audit_logs.subject_id", "audit_logs.details", "audit_logs.ip", "audit_logs.created_at").
		SelectRaw("shops.name as shop_name").
		SelectRaw("users.name as user_name").
		LeftJoin("shops", "shops.id", "=", "audit_logs.shop_id").
		LeftJoin("users", "users.id", "=", "audit_logs.user_id").
		WhereGe("audit_logs.created_at", start).
		WhereLt("audit_logs.created_at", end)

	filters := map[string]string{"from": span.From.String(), "to": span.To.String(), "group": "", "user": "", "shop": ""}

	if shop != nil {
		q = q.WhereEq("audit_logs.shop_id", shop.ID)
	} else if id, err := strconv.ParseInt(query.Get("shop"), 10, 64); err == nil && id > 0 {
		q = q.WhereEq("audit_logs.shop_id", id)
		filters["shop"] = query.Get("shop")
	}

	if group := query.Get("group"); isGroup(group) {
		q = q.WhereLike("audit_logs.action", group+".%", true)
		filters["group"] = group
	}
	if id, err := strconv.ParseInt(query.Get("user"), 10, 64); err == nil && id > 0 {
		q = q.WhereEq("audit_logs.user_id", id)
		filters["user"] = query.Get("user")
	}

	entries, err := q.OrderByDesc("audit_logs.created_at").OrderByDesc("audit_logs.id").Paginate[Entry](r, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"entries": entries,
		"filters": filters,
		"groups":  audit.Groups,
		"members": members,
		"admin":   shop == nil,
	}
	if shop != nil {
		props["shop"] = shop
	} else {
		props["shops"] = shops
	}

	return inertia.Render("Staff/Activity", props)
}

func isGroup(group string) bool {
	for _, known := range audit.Groups {
		if group == known {
			return true
		}
	}

	return false
}
