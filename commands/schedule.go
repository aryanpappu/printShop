package commands

import (
	"context"
	"time"

	"go.laravel.com/queue"
	"go.laravel.com/schedule"

	"app/support/heartbeat"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	// File retention: abandoned uploads and the files of old finished orders.
	// The lock lives in the cache store (database in production), so a slow
	// run is never doubled and only one scheduler runs it.
	s.Call("uploads:prune", pruneUploadsTask).
		HourlyAt(17).
		WithoutOverlappingFor(time.Hour).
		OnOneRunner()

	// The public demo goes back to its starting state at 02:00 Nepal time,
	// only when DEMO_MODE=true.
	s.Call("demo:reset", resetDemoTask).
		DailyAt(DemoResetAt).
		When(demoModeOn).
		WithoutOverlappingFor(30 * time.Minute).
		OnOneRunner()

	// The activity log keeps AUDIT_LOG_DAYS (default 365) days.
	s.Call("audit:prune", pruneAuditLogTask).
		DailyAt("03:30").
		WithoutOverlappingFor(time.Hour).
		OnOneRunner()

	// Heartbeats for the Docker health checks: the scheduler writes its own
	// file and queues a job that writes the queue worker's.
	s.Call("heartbeat", beat).EveryMinute()
}

func beat(ctx context.Context) error {
	if err := heartbeat.Touch(ctx, heartbeat.Scheduler); err != nil {
		return err
	}
	_, err := queue.Dispatch(ctx, heartbeat.Beat{})
	return err
}
