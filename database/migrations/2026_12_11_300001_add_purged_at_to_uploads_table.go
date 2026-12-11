package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPurgedAtToUploadsTable records when the retention job deleted an
// upload's stored file. The row stays so the order keeps its history.
func addPurgedAtToUploadsTable(ctx context.Context) error {
	return schema.Alter(ctx, "uploads", func(table *schema.Blueprint) {
		table.Timestamp("purged_at").Nullable()

		// The retention job looks for files that were never put on an order.
		table.Index("order_id", "created_at")
	})
}
