package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/services"
)

// PruneAuditLog deletes activity log entries older than AUDIT_LOG_DAYS
// (default 365). AUDIT_LOG_DAYS=0 keeps them forever. It returns how many
// entries it deleted.
func PruneAuditLog(ctx context.Context) (int64, error) {
	days := services.From(ctx).AuditLogDays
	if days <= 0 {
		return 0, nil
	}

	cutoff := date.Now(ctx).AddDate(0, 0, -days)
	deleted, err := db.Table("audit_logs").WhereLt("created_at", cutoff).Delete(ctx)
	if err != nil {
		return 0, fmt.Errorf("prune audit log: %w", err)
	}

	return deleted, nil
}

func pruneAuditLogTask(ctx context.Context) error {
	_, err := PruneAuditLog(ctx)

	return err
}

// PruneAuditLogCommand runs the activity log's retention by hand:
//
//	./app audit:prune
type PruneAuditLogCommand struct{}

func (*PruneAuditLogCommand) Name() string { return "audit:prune" }
func (*PruneAuditLogCommand) Description() string {
	return "Delete activity log entries older than AUDIT_LOG_DAYS"
}

func (*PruneAuditLogCommand) Run(ctx context.Context, c *console.Console) error {
	deleted, err := PruneAuditLog(ctx)
	if err != nil {
		return err
	}

	c.Successf("Deleted %d old activity log entr(ies).", deleted)

	return nil
}
