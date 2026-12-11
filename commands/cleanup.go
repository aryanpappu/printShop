package commands

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/services"
)

// pruneBatch is how many uploads the retention job loads at a time.
const pruneBatch = 200

// PruneResult counts what one run of the retention job did.
type PruneResult struct {
	// OrphansDeleted counts uploads that never made it onto an order and were
	// deleted, row and file.
	OrphansDeleted int
	// FilesPurged counts files of collected or cancelled orders that were
	// deleted while their upload rows were kept and marked purged.
	FilesPurged int
	// Failed counts files that couldn't be deleted. They are tried again on
	// the next run.
	Failed int
}

// PruneUploads enforces the file retention policy:
//
//   - uploads never attached to an order are deleted, row and file, once
//     they are older than Retention.OrphanHours;
//   - the stored files of orders that were collected or cancelled more than
//     Retention.Days ago are deleted, and their uploads marked purged_at, so
//     the order and its line items stay for the shop's records.
//
// Retention.Days = 0 turns the second step off.
func PruneUploads(ctx context.Context) (PruneResult, error) {
	retention := services.From(ctx).Retention
	now := date.Now(ctx)
	disk := storage.Use("local")

	var result PruneResult

	orphanCutoff := now.Add(-time.Duration(retention.OrphanHours) * time.Hour)
	err := eachUpload(ctx, func(after uuid.UUID) ([]models.Upload, error) {
		return model.Query[models.Upload]().
			WhereNull("order_id").
			WhereLt("created_at", orphanCutoff).
			WhereNotExists(db.Table("order_items").WhereColumn("order_items.upload_id", "=", "uploads.id")).
			WhereGt("id", after).
			OrderBy("id").
			Limit(pruneBatch).
			Get(ctx)
	}, func(upload models.Upload) error {
		// Remove the row first, and only while it's still unclaimed, so an
		// order placed at this moment gets a clean "upload again" error
		// instead of an order whose file is gone.
		deleted, err := model.Query[models.Upload]().WhereEq("id", upload.ID).WhereNull("order_id").Delete(ctx)
		if err != nil || deleted == 0 {
			return err
		}
		if err := disk.Delete(ctx, upload.Path); err != nil {
			result.Failed++
			slog.WarnContext(ctx, "Couldn't delete an orphaned upload's file.", "upload", upload.ID, "shop", upload.ShopID, "error", err)

			return nil
		}
		result.OrphansDeleted++

		return nil
	})
	if err != nil {
		return result, fmt.Errorf("prune uploads: orphans: %w", err)
	}

	if retention.Days > 0 {
		purgeCutoff := now.AddDate(0, 0, -retention.Days)
		finished := db.Table("orders").
			WhereColumn("orders.id", "=", "uploads.order_id").
			WhereIn("orders.status", []models.OrderStatus{models.Collected, models.Cancelled}).
			WhereLt("orders.updated_at", purgeCutoff)

		err = eachUpload(ctx, func(after uuid.UUID) ([]models.Upload, error) {
			return model.Query[models.Upload]().
				WhereNull("purged_at").
				WhereExists(finished).
				WhereGt("id", after).
				OrderBy("id").
				Limit(pruneBatch).
				Get(ctx)
		}, func(upload models.Upload) error {
			if err := disk.Delete(ctx, upload.Path); err != nil {
				result.Failed++
				slog.WarnContext(ctx, "Couldn't purge an order's file.", "upload", upload.ID, "order", upload.OrderID, "shop", upload.ShopID, "error", err)

				return nil
			}
			if _, err := model.Query[models.Upload]().WhereEq("id", upload.ID).Update(ctx, db.Values{"purged_at": now}); err != nil {
				return err
			}
			result.FilesPurged++

			return nil
		})
		if err != nil {
			return result, fmt.Errorf("prune uploads: purge: %w", err)
		}
	}

	if result != (PruneResult{}) {
		slog.InfoContext(ctx, "Pruned uploads.",
			"orphans_deleted", result.OrphansDeleted,
			"files_purged", result.FilesPurged,
			"failed", result.Failed,
			"retention_days", retention.Days,
		)
	}

	return result, nil
}

// eachUpload walks the uploads that load returns in pages ordered by ID, so
// an upload that fails is skipped rather than loaded again forever.
func eachUpload(ctx context.Context, load func(after uuid.UUID) ([]models.Upload, error), handle func(models.Upload) error) error {
	var after uuid.UUID
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		uploads, err := load(after)
		if err != nil {
			return err
		}
		for _, upload := range uploads {
			if err := handle(upload); err != nil {
				return err
			}
			after = upload.ID
		}
		if len(uploads) < pruneBatch {
			return nil
		}
	}
}

// pruneUploadsTask is the scheduled form of PruneUploads.
func pruneUploadsTask(ctx context.Context) error {
	_, err := PruneUploads(ctx)

	return err
}

// PruneUploadsCommand runs the retention job by hand:
//
//	./app uploads:prune
type PruneUploadsCommand struct{}

func (*PruneUploadsCommand) Name() string { return "uploads:prune" }
func (*PruneUploadsCommand) Description() string {
	return "Delete abandoned uploads and the files of old collected or cancelled orders"
}

func (*PruneUploadsCommand) Run(ctx context.Context, c *console.Console) error {
	result, err := PruneUploads(ctx)
	if err != nil {
		return err
	}

	c.Successf("Deleted %d abandoned upload(s) and purged %d order file(s).", result.OrphansDeleted, result.FilesPurged)
	if result.Failed > 0 {
		c.Warn(fmt.Sprintf("%d file(s) couldn't be deleted; they'll be tried again on the next run.", result.Failed))
	}

	return nil
}
