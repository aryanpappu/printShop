package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/home"
	"app/handlers/orderfiles"
	"app/handlers/orders"
	"app/handlers/queue"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/shoporders"
	"app/support/security"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")

	shop := routing.Matches(`[a-z0-9-]+`)
	route.Get("/s/{shop}", orders.Create).Where("shop", shop).Name("orders.create")
	route.Post("/s/{shop}/orders", orders.Store).Where("shop", shop).Name("orders.store").
		Middleware(security.ThrottleOrders{})
	route.Get("/orders/{order}", orders.Show).Where("order", routing.UUID).Name("orders.show")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Prefix("/staff").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", queue.Index).Name("dashboard")
		route.Patch("/orders/{order}", shoporders.Update).Where("order", routing.UUID).Name("shoporders.update")
		route.Get("/orders/{order}/files/{item}", orderfiles.Show).
			Where("order", routing.UUID).Where("item", routing.Number).Name("orderfiles.show")
		route.Get("/settings", settings.Edit).Name("settings.edit")
		route.Put("/settings", settings.Update).Name("settings.update")
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	accounts(route)
	reporting(route)
	counter(route)
	paymentRoutes(route)
	business(route)
	files(route)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
