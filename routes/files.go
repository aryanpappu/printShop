package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/ppsheets"
	"app/handlers/shophours"
)

// files registers the owner's opening hours and PP photo price, and the
// print-ready PP photo sheets staff download.
func files(route *routing.Router) {
	route.Prefix("/staff").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/settings/hours", shophours.Show).Name("shophours.show")
		route.Put("/settings/hours", shophours.Update).Name("shophours.update")
		route.Post("/settings/closures", shophours.StoreClosure).Name("shopclosures.store")
		route.Delete("/settings/closures/{closure}", shophours.DestroyClosure).
			Where("closure", routing.Number).Name("shopclosures.destroy")
		route.Put("/settings/pp-photos", shophours.UpdatePhotoSet).Name("shophours.ppphotos")

		route.Get("/orders/{order}/pp-sheets/{item}", ppsheets.Show).
			Where("order", routing.UUID).Where("item", routing.Number).Name("ppsheets.show")
	})
}
