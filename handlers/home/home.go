package home

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

// ListedShop is what the public home page shows of a shop.
type ListedShop struct {
	Slug    string `json:"slug" db:"slug"`
	Name    string `json:"name" db:"name"`
	Address string `json:"address" db:"address"`
}

// Show is the public home page. It lists the shops that take orders only
// when the platform turns the directory on (SHOP_DIRECTORY, or demo mode),
// and then only what a customer needs to find one.
func Show(r *web.Request) *web.Response {
	shops := []ListedShop{}
	directory := services.From(r).ShopDirectory

	if directory {
		listed, err := db.Table("shops").
			Select("slug", "name", "address").
			WhereRaw("accepting_orders is not false").
			WhereEq("status", "active").
			OrderBy("name").
			Limit(50).
			Get[ListedShop](r)
		if err != nil {
			return web.Fail(err)
		}
		shops = listed
	}

	return inertia.Render("Home", inertia.Props{"shops": shops, "directory": directory})
}
