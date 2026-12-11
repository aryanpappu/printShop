package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	// File retention: abandoned uploads and the files of old finished orders.
	// The lock lives in the cache store (database in production), so a slow
	// run is never doubled and only one scheduler runs it.
	s.Call("uploads:prune", pruneUploadsTask).
		HourlyAt(17).
		WithoutOverlappingFor(time.Hour).
		OnOneRunner()
}
