package listeners

import (
	"context"
	"fmt"
	"log/slog"

	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/events"
	"app/models"
	"app/notifications"
)

// NotifyCustomerWhenReady texts the customer when staff mark their order
// ready, if they left a phone number. The text itself goes out from the queue
// worker, which retries it if the SMS provider is down, so the counter never
// waits on the provider.
func NotifyCustomerWhenReady(ctx context.Context, e events.OrderStatusChanged) error {
	if e.To != models.Ready || e.From == models.Ready || e.CustomerPhone == "" {
		return nil
	}

	number, ok := notifications.SMSNumber(e.CustomerPhone)
	if !ok {
		slog.WarnContext(ctx, "Order ready, but the customer's phone number can't receive texts.", "order", e.OrderID)

		return nil
	}

	shop, err := model.Find[models.Shop](ctx, e.ShopID)
	if err != nil {
		return fmt.Errorf("notify customer: load shop: %w", err)
	}

	ready := notifications.OrderReady{Code: e.Code, ShopName: shop.Name}
	if err := notification.Queue(ctx, ready, notification.Routes{"sms": number}); err != nil {
		return fmt.Errorf("notify customer: queue sms for order %s: %w", e.OrderID, err)
	}

	return nil
}
