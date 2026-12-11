package adminshops

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	customerorders "app/handlers/orders"
	"app/models"
	"app/support/audit"
)

type StoreShop struct {
	Name          string `json:"name"`
	Slug          string `json:"slug" transform:"lowercase"`
	Address       string `json:"address"`
	Phone         string `json:"phone"`
	OwnerName     string `json:"owner_name"`
	OwnerEmail    string `json:"owner_email" transform:"lowercase"`
	OwnerPassword string `json:"owner_password"`
}

func (StoreShop) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.AdministerPlatform())
}

func (f *StoreShop) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Slug, rule.Required, rule.Min(3), rule.Max(60),
			rule.Regex(`^[a-z0-9]+(-[a-z0-9]+)*$`).Message("The web address may only use lowercase letters, numbers and single dashes."),
			rule.Unique("shops", "slug").Message("Another shop already uses this web address.")),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(20), rule.Regex(`^[0-9+\- ]*$`)),
		rule.Field(&f.OwnerName, rule.Required, rule.Max(100)).Label("owner's name"),
		rule.Field(&f.OwnerEmail, rule.Required, rule.Email, rule.Max(255),
			rule.Unique("users", "email").IgnoreCase().Message("Someone already has an account with this email.")).Label("owner's email"),
		rule.Field(&f.OwnerPassword, rule.Required, rule.Min(8), hash.Password).Label("owner's password"),
	)
}

type UpdateShop struct {
	AcceptingOrders *bool `json:"accepting_orders"`
}

func (UpdateShop) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.AdministerPlatform())
}

func (f *UpdateShop) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AcceptingOrders, rule.Required, rule.Boolean),
	)
}

// ShopSummary is a shop as the platform admin sees it in the list.
type ShopSummary struct {
	models.Shop
	OrdersCount     int64 `json:"orders_count"`
	OpenOrdersCount int64 `json:"open_orders_count"`
	MembersCount    int64 `json:"members_count"`
	// OrderURL is the shop's public order page, built from APP_URL.
	OrderURL string `json:"order_url"`
}

type shopCount struct {
	ShopID int64
	Total  int64
}

// Index lists every shop on the platform with how busy it is.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdministerPlatform()); err != nil {
		return web.Fail(err)
	}

	shops, err := model.Query[models.Shop]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	orders, err := countByShop(r, db.Table("orders"))
	if err != nil {
		return web.Fail(err)
	}
	open, err := countByShop(r, db.Table("orders").WhereIn("status", models.OpenStatuses))
	if err != nil {
		return web.Fail(err)
	}
	members, err := countByShop(r, db.Table("users").WhereNotNull("shop_id"))
	if err != nil {
		return web.Fail(err)
	}

	summaries := make([]ShopSummary, len(shops))
	for i, shop := range shops {
		orderURL, err := customerorders.PublicURL(r, shop)
		if err != nil {
			return web.Fail(err)
		}
		summaries[i] = ShopSummary{
			OrderURL:        orderURL,
			Shop:            shop,
			OrdersCount:     orders[shop.ID],
			OpenOrdersCount: open[shop.ID],
			MembersCount:    members[shop.ID],
		}
	}

	return inertia.Render("Admin/Shops", inertia.Props{"shops": summaries})
}

// Store opens a new shop together with its first owner's account.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreShop]()
	if err != nil {
		return web.Fail(err)
	}

	shop := models.Shop{Slug: form.Slug, Name: form.Name, Address: form.Address, Phone: form.Phone}
	_, err = actions.OpenShopWithOwner(r, &shop, actions.NewAccount{
		Name:     form.OwnerName,
		Email:    form.OwnerEmail,
		Password: form.OwnerPassword,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", shop.Name+" is open. Its owner can log in now.")

	return web.RedirectRoute("admin")
}

// Update switches a shop's online ordering on or off.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateShop]()
	if err != nil {
		return web.Fail(err)
	}

	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &shop, db.Values{"accepting_orders": *form.AcceptingOrders}); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action: audit.ShopOrdersToggled, ShopID: new(shop.ID), SubjectType: "shop", SubjectID: audit.ID(shop.ID),
		Details: map[string]any{"accepting_orders": *form.AcceptingOrders},
	})

	state := "paused"
	if *form.AcceptingOrders {
		state = "taking orders again"
	}
	inertia.Flash(r, "toast", shop.Name+" is "+state+".")

	return web.RedirectRoute("admin")
}

func countByShop(r *web.Request, query *db.Query) (map[int64]int64, error) {
	rows, err := query.Select("shop_id").SelectRaw("count(*) as total").GroupBy("shop_id").Get[shopCount](r)
	if err != nil {
		return nil, err
	}

	counts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		counts[row.ShopID] = row.Total
	}

	return counts, nil
}
