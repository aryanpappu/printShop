package listeners

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
	"app/support/audit"
)

// AuditOrderChanged records staff moving an order or marking it paid. Only
// changes someone signed in made are recorded; the details carry the
// order's code and the move, never the customer's name or phone.
func AuditOrderChanged(ctx context.Context, e model.Updated[models.Order]) error {
	if models.SignedInUser(ctx) == nil {
		return nil
	}

	order := e.Model
	for column, action := range map[string]string{"status": audit.OrderStatus, "payment_status": audit.OrderPayment} {
		change, ok := e.Changed(column)
		if !ok {
			continue
		}
		audit.Record(ctx, audit.Entry{
			Action:      action,
			ShopID:      new(order.ShopID),
			SubjectType: "order",
			SubjectID:   order.ID.String(),
			Details:     map[string]any{"code": order.Code, "from": fmt.Sprint(change.Old), "to": fmt.Sprint(change.New)},
		})
	}

	return nil
}

// AuditCounterOrder records a walk-in order staff entered at the counter.
func AuditCounterOrder(ctx context.Context, e model.Created[models.Order]) error {
	order := e.Model
	if order.Source != models.Counter || models.SignedInUser(ctx) == nil {
		return nil
	}

	audit.Record(ctx, audit.Entry{
		Action:      audit.OrderCounter,
		ShopID:      new(order.ShopID),
		SubjectType: "order",
		SubjectID:   order.ID.String(),
		Details: map[string]any{
			"code": order.Code, "total_paisa": order.TotalPaisa,
			"status": string(order.Status), "payment": string(order.PaymentStatus),
		},
	})

	return nil
}
