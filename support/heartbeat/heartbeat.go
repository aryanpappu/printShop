// Package heartbeat lets the Docker health checks of the queue worker and
// the scheduler notice when either has stopped working.
//
// Every minute the scheduler writes its own heartbeat file and queues a
// [Beat] job, which the queue worker runs to write the queue's file. The
// image's `healthcheck scheduler` and `healthcheck queue` modes fail when
// their file is older than a few minutes, so Docker marks a stuck container
// unhealthy (and `docker compose ps` shows it).
package heartbeat

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"go.laravel.com/config"
)

// Names of the heartbeat files, one per kind of container.
const (
	Scheduler = "scheduler"
	Queue     = "queue"
)

// Path is where the heartbeat called name is kept:
// storage/framework/heartbeats/<name>.
func Path(ctx context.Context, name string) string {
	return config.From(ctx).App.StoragePath("framework", "heartbeats", name)
}

// Touch writes the heartbeat called name with the current time.
func Touch(ctx context.Context, name string) error {
	path := Path(ctx, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	stamp := []byte(time.Now().UTC().Format(time.RFC3339) + "\n")
	return os.WriteFile(path, stamp, 0o644)
}

// Age is how long ago the heartbeat called name was last written.
func Age(ctx context.Context, name string) (time.Duration, error) {
	info, err := os.Stat(Path(ctx, name))
	if err != nil {
		return 0, err
	}
	return time.Since(info.ModTime()), nil
}

// Beat is the queued job that proves the queue worker runs jobs.
type Beat struct{}

// Handle writes the queue's heartbeat.
func (Beat) Handle(ctx context.Context) error {
	return Touch(ctx, Queue)
}
