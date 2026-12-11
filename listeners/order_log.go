package listeners

import (
	"context"
	"fmt"
	"log/slog"

	"go.laravel.com/model"

	"app/models"
)

// Order log lines carry the order's ID, code and shop, never the customer's
// name or phone number, so logs can be shipped anywhere.

// LogOrderPlaced records each new order.
func LogOrderPlaced(ctx context.Context, e model.Created[models.Order]) error {
	order := e.Model
	slog.InfoContext(ctx, "Order placed.",
		"order", order.ID,
		"code", order.Code,
		"shop", order.ShopID,
		"total_paisa", order.TotalPaisa,
		"collage_sheets", order.CollageSheets,
	)

	return nil
}

// LogOrderChanged records status and payment changes made at the counter.
func LogOrderChanged(ctx context.Context, e model.Updated[models.Order]) error {
	order := e.Model
	for _, column := range []string{"status", "payment_status"} {
		change, ok := e.Changed(column)
		if !ok {
			continue
		}

		slog.InfoContext(ctx, "Order "+column+" changed.",
			"order", order.ID,
			"code", order.Code,
			"shop", order.ShopID,
			"from", fmt.Sprint(change.Old),
			"to", fmt.Sprint(change.New),
		)
	}

	return nil
}
