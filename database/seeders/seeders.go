package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/services"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// database adds the demo shop (with its logins and sample orders) in demo
// mode and outside production, and the platform admin when SEED_ADMIN_EMAIL
// and SEED_ADMIN_PASSWORD are set. It's safe to run again: an existing demo
// shop is left as it is, and accounts are only ever created, never changed.
//
// In production without DEMO_MODE=true it creates no shop and no shop
// login: a real shop is opened by a platform admin at /admin.
func database(ctx context.Context) error {
	if services.From(ctx).Demo.Enabled || config.From(ctx).App.Env != config.Production {
		if err := seedDemo(ctx); err != nil {
			return err
		}
	}

	return admin(ctx)
}
