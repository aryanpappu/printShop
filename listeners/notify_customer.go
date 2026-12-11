package listeners

import (
	"context"
	"fmt"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/events"
	"app/models"
	"app/notifications"
	"app/services"
)

// NotifyCustomerWhenReady queues the "ready" text when staff mark an order
// ready, if the customer left a phone number. The listener itself runs
// during the request; the text goes out from the queue worker, which retries
// it if the SMS provider is down, so the counter never waits on the provider.
//
// Each order is texted at most once: an order moved back to printing and
// marked ready again doesn't text the customer a second time.
func NotifyCustomerWhenReady(ctx context.Context, e events.OrderStatusChanged) error {
	if e.To != models.Ready || e.From == models.Ready || e.CustomerPhone == "" {
		return nil
	}

	number, ok := notifications.SMSNumber(e.CustomerPhone)
	if !ok {
		slog.WarnContext(ctx, "Order ready, but the customer's phone number can't receive texts.", "order", e.OrderID)

		return nil
	}

	settings := services.From(ctx).SMS
	if !notifications.IsNepaliNumber(number) && !settings.AllowInternational {
		slog.WarnContext(ctx, "Order ready, but the customer's number is outside Nepal and SMS_ALLOW_INTERNATIONAL is off.", "order", e.OrderID)

		return nil
	}

	shop, err := model.Find[models.Shop](ctx, e.ShopID)
	if err != nil {
		return fmt.Errorf("notify customer: load shop: %w", err)
	}

	// The text goes out in the language the order was placed in.
	locale, err := db.Table("orders").WhereEq("id", e.OrderID).Value[string](ctx, "locale")
	if err != nil && !db.IsNotFound(err) {
		return fmt.Errorf("notify customer: load order %s language: %w", e.OrderID, err)
	}

	// Mark the order texted and queue the text in one transaction, so two
	// "ready" taps at once can't both text, and the job is pushed only once
	// the mark is saved.
	return db.Transaction(ctx, func(ctx context.Context) error {
		claimed, err := db.Table("orders").
			WhereEq("id", e.OrderID).
			WhereNull("ready_notified_at").
			Update(ctx, db.Values{"ready_notified_at": date.Now(ctx)})
		if err != nil {
			return fmt.Errorf("notify customer: mark order %s texted: %w", e.OrderID, err)
		}
		if claimed == 0 {
			return nil
		}

		ready := notifications.OrderReady{Code: e.Code, ShopName: shop.Name, Locale: locale}
		if err := notification.Queue(ctx, ready, notifications.SMSRoutes(settings.Sender, number)); err != nil {
			return fmt.Errorf("notify customer: queue sms for order %s: %w", e.OrderID, err)
		}

		return nil
	})
}
