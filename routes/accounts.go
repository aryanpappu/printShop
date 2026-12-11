package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/account"
	"app/handlers/adminshops"
	"app/handlers/memberpasswords"
	"app/handlers/passwords"
	"app/handlers/team"
)

// accounts holds the routes for people: a shop's team, each user's own
// account, and the platform admin's list of shops.
func accounts(route *routing.Router) {
	// Changes to accounts and passwords are worth guessing at, so each user
	// gets a few a minute.
	throttle := middleware.ThrottlePerMinute(10).WithBucket("accounts")
	passwordThrottle := middleware.ThrottlePerMinute(6).WithBucket("passwords")

	route.Prefix("/staff").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/team", team.Index).Name("team.index")
		route.Post("/team", team.Store).Middleware(throttle).Name("team.store")
		route.Patch("/team/{member}", team.Update).Where("member", routing.Number).Middleware(throttle).Name("team.update")
		route.Delete("/team/{member}", team.Destroy).Where("member", routing.Number).Middleware(throttle).Name("team.destroy")
		route.Put("/team/{member}/password", memberpasswords.Update).
			Where("member", routing.Number).Middleware(passwordThrottle).Name("memberpasswords.update")

		route.Get("/account", account.Edit).Name("account.edit")
		route.Put("/account", account.Update).Middleware(passwordThrottle).Name("account.update")
		route.Put("/account/password", passwords.Update).Middleware(passwordThrottle).Name("passwords.update")
	})

	route.Prefix("/admin").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", adminshops.Index).Name("admin")
		route.Post("/shops", adminshops.Store).Middleware(throttle).Name("adminshops.store")
		route.Patch("/shops/{shop}", adminshops.Update).
			Where("shop", routing.Matches(`[a-z0-9-]+`)).Middleware(throttle).Name("adminshops.update")
	})
}
