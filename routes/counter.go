package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/counterorders"
	"app/handlers/orderzip"
	"app/handlers/services"
)

// counter registers what staff use at a busy counter: walk-in orders, the
// owner's service catalogue and downloading an order's files as one ZIP.
func counter(route *routing.Router) {
	route.Prefix("/staff").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/orders/new", counterorders.Create).Name("counterorders.create")
		route.Post("/orders", counterorders.Store).Name("counterorders.store")
		route.Get("/orders/{order}/files.zip", orderzip.Show).Where("order", routing.UUID).Name("orderzip.show")

		route.Get("/services", services.Index).Name("services.index")
		route.Post("/services", services.Store).Name("services.store")
		route.Put("/services/{service}", services.Update).Where("service", routing.Number).Name("services.update")
		route.Delete("/services/{service}", services.Destroy).Where("service", routing.Number).Name("services.destroy")
	})
}
