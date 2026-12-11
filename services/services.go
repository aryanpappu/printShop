package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Retention Retention
}

// Retention says how long customers' files are kept (see commands/cleanup.go).
type Retention struct {
	// OrphanHours is how long an upload that never made it onto an order is
	// kept before it is deleted (UPLOAD_ORPHAN_HOURS, default 24).
	OrphanHours int
	// Days is how long the files of collected or cancelled orders are kept
	// before they are purged (UPLOAD_RETENTION_DAYS, default 7).
	Days int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Retention: Retention{
			OrphanHours: max(env.Int("UPLOAD_ORPHAN_HOURS", 24), 1),
			Days:        max(env.Int("UPLOAD_RETENTION_DAYS", 7), 0),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
