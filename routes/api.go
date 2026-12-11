package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/uploads"
	"app/support/security"
)

// UploadsPerMinute is how many files one IP address may upload a minute. An
// order of a dozen photos and a few documents fits in one minute; the daily
// byte quotas (services.Uploads) cap the rest.
const UploadsPerMinute = 40

func API(route *routing.Router, cfg *config.Config) {
	route.Post("/shops/{shop}/uploads", uploads.Store).
		Where("shop", routing.Matches(`[a-z0-9-]+`)).
		Limits(web.Limits{Uploads: (uploads.MaxKilobytes + 1024) << 10, Files: 1}).
		Middleware(security.SameOrigin{}, middleware.ThrottlePerMinute(UploadsPerMinute).WithBucket("uploads"))

	// The order page polls a Word or PowerPoint file every few seconds while
	// it converts, and fetches the converted PDF for its thumbnail.
	route.Get("/shops/{shop}/uploads/{upload}", uploads.Show).
		Where("shop", routing.Matches(`[a-z0-9-]+`)).Where("upload", routing.UUID).
		Middleware(middleware.ThrottlePerMinute(UploadPollsPerMinute).WithBucket("upload-polls"))
	route.Get("/shops/{shop}/uploads/{upload}/pdf", uploads.Preview).
		Where("shop", routing.Matches(`[a-z0-9-]+`)).Where("upload", routing.UUID).
		Middleware(security.SameOrigin{}, middleware.ThrottlePerMinute(UploadsPerMinute).WithBucket("upload-previews"))
}

// UploadPollsPerMinute is how often one IP address may ask for an upload's
// status: a phone polls each converting file every 2 seconds.
const UploadPollsPerMinute = 240
