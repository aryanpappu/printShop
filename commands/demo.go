package commands

import (
	"context"
	"errors"

	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/database/seeders"
	"app/services"
)

// ResetDemo rebuilds the public demo shop: visitors' orders, files, team
// members and settings go, and the demo logins, sample orders and history
// come back. It runs only in demo mode (DEMO_MODE=true) or outside
// production, so it can't wipe a real shop by mistake.
//
//	./app demo:reset
type ResetDemo struct{}

func (*ResetDemo) Name() string { return "demo:reset" }
func (*ResetDemo) Description() string {
	return "Rebuild the demo shop with its logins and sample orders (DEMO_MODE only)"
}

func (*ResetDemo) Run(ctx context.Context, c *console.Console) error {
	if err := canResetDemo(ctx); err != nil {
		return err
	}
	if err := seeders.ResetDemo(ctx); err != nil {
		return err
	}

	demo := services.From(ctx).Demo
	c.Successf("The demo shop is ready at /s/%s. Logins: %s and %s.", services.DemoShopSlug, demo.OwnerEmail, demo.StaffEmail)

	return nil
}

func canResetDemo(ctx context.Context) error {
	if services.From(ctx).Demo.Enabled || config.From(ctx).App.Env != config.Production {
		return nil
	}

	return errors.New("demo:reset only runs with DEMO_MODE=true (or outside production), so it can't delete a real shop's data")
}

// DemoResetAt is when the nightly reset runs: 02:00 in Nepal, which is 20:15
// UTC (Nepal is UTC+5:45 all year; the scheduler counts in UTC).
const DemoResetAt = "20:15"

// resetDemoTask is the scheduled form of demo:reset; the schedule runs it
// only in demo mode.
func resetDemoTask(ctx context.Context) error {
	return seeders.ResetDemo(ctx)
}

func demoModeOn(ctx context.Context) (bool, error) {
	return services.From(ctx).Demo.Enabled, nil
}
