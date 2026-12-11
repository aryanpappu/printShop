package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/uploads"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/shops/{shop}/uploads", uploads.Store).
		Where("shop", routing.Matches(`[a-z0-9-]+`)).
		Limits(web.Limits{Uploads: (uploads.MaxKilobytes + 1024) << 10, Files: 1}).
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("uploads"))
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
