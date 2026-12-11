package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/activity"
	"app/handlers/adminshops"
	"app/handlers/discounts"
	"app/handlers/expenses"
	"app/handlers/sessions"
	"app/handlers/signup"
	"app/handlers/twofactor"
)

// business registers running the shop and the platform: discounts,
// expenses, the activity log, two-factor login, shop sign-up and the
// platform admin's approvals.
func business(route *routing.Router) {
	// Sign-up opens an account and a shop, so one address gets a few a
	// minute and a few dozen a day.
	signupThrottle := middleware.ThrottlePerMinute(6).WithBucket("signup")
	signupDaily := middleware.ThrottlePerDay(20).WithBucket("signup-daily")
	twoFactorThrottle := middleware.ThrottlePerMinute(10).WithBucket("two-factor-setup")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/signup", signup.Create).Name("signup")
		route.Post("/signup", signup.Store).Middleware(signupThrottle, signupDaily).Name("signup.store")
		route.Get("/login/two-factor", sessions.TwoFactor).Name("login.two-factor")
		route.Post("/login/two-factor", sessions.VerifyTwoFactor).Name("login.two-factor.verify")
	})

	route.Prefix("/staff").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Put("/settings/discounts", discounts.Update).Name("discounts.update")

		route.Get("/expenses", expenses.Index).Name("expenses.index")
		route.Post("/expenses", expenses.Store).Name("expenses.store")
		route.Delete("/expenses/{expense}", expenses.Destroy).Where("expense", routing.Number).Name("expenses.destroy")

		route.Get("/activity", activity.Index).Name("activity.index")

		route.Post("/account/two-factor", twofactor.Store).Middleware(twoFactorThrottle).Name("twofactor.store")
		route.Put("/account/two-factor", twofactor.Update).Middleware(twoFactorThrottle).Name("twofactor.update")
		route.Delete("/account/two-factor", twofactor.Destroy).Middleware(twoFactorThrottle).Name("twofactor.destroy")
		route.Post("/account/two-factor/recovery-codes", twofactor.RecoveryCodes).Middleware(twoFactorThrottle).Name("twofactor.codes")
	})

	route.Prefix("/admin").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Put("/shops/{shop}/status", adminshops.Status).
			Where("shop", routing.Matches(`[a-z0-9-]+`)).Name("adminshops.status")
		route.Get("/activity", activity.Admin).Name("admin.activity")
		route.Post("/two-factor/reset", twofactor.Reset).Middleware(twoFactorThrottle).Name("admin.twofactor.reset")
	})
}
