package routes

import (
	"context"
	"net/http"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Bare registers routes outside the web and API stacks: no session, no
// cookies, no CSRF.
func Bare(route *routing.Router, cfg *config.Config) {
	route.Get("/ready", ready).Name("ready")
	pwaRoutes(route)
}

// ready is the readiness check for load balancers and monitors. Unlike /up,
// which only says the process is running, it answers 200 only when the
// database answers too, and 503 otherwise.
func ready(r *web.Request) *web.Response {
	ctx, cancel := context.WithTimeout(r, 2*time.Second)
	defer cancel()

	if _, err := db.From(ctx).SelectOne[int](ctx, "SELECT 1"); err != nil {
		r.Report(err)

		return web.JSON(map[string]string{"status": "unavailable", "database": "down"}).
			WithStatus(http.StatusServiceUnavailable).
			WithHeader("Cache-Control", "no-store")
	}

	return web.JSON(map[string]string{"status": "ok", "database": "up"}).WithHeader("Cache-Control", "no-store")
}
