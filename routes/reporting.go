package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/reports"
	"app/handlers/shoporders"
)

// reporting registers the staff order history and the owner's reports.
func reporting(route *routing.Router) {
	route.Prefix("/staff").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/orders", shoporders.Index).Name("shoporders.index")
		route.Get("/orders/{order}", shoporders.Show).Where("order", routing.UUID).Name("shoporders.show")
		route.Get("/reports", reports.Index).Name("reports.index")
		route.Get("/reports.csv", reports.Export).Name("reports.export")
	})
}
