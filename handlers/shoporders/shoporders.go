package shoporders

import (
	"context"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type UpdateOrder struct {
	Status        validation.Sometimes[models.OrderStatus]   `json:"status"`
	PaymentStatus validation.Sometimes[models.PaymentStatus] `json:"payment_status"`
	// PaymentMethod is how a paid order was paid (CASH, FONEPAY or BANK);
	// see paymentValues.
	PaymentMethod validation.Sometimes[string] `json:"payment_method"`
}

func (f *UpdateOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.Pending, models.Printing, models.Ready, models.Collected, models.Cancelled)),
		rule.Field(&f.PaymentStatus, rule.In(models.Unpaid, models.Paid)),
		rule.Field(&f.PaymentMethod, rule.In(models.ManualPaymentMethods...)),
	)
}

// Update moves an order along the queue or marks it paid at the counter.
//
// The order is locked while the change is checked and saved, so two staff
// tapping at the same moment can't both move it (such as Ready→Collected
// and Ready→Cancelled), and the Ready text is sent once.
func Update(r *web.Request) *web.Response {
	order, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateOrder]()
	if err != nil {
		return web.Fail(err)
	}

	var previous models.OrderStatus
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.Order]().WhereEq("id", order.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		order = locked
		previous = order.Status

		values := db.Values{}
		if form.Status.Present {
			if !order.Status.CanMoveTo(form.Status.Value) {
				return invalid("status", "This order can't move from "+string(order.Status)+" to "+string(form.Status.Value)+". Someone may have just changed it; reload to see where it is now.")
			}
			values["status"] = form.Status.Value
		}
		if form.PaymentStatus.Present {
			// Revenue leaves cancelled orders out, so their payment is
			// settled as it stood when they were cancelled.
			if order.Status == models.Cancelled || (form.Status.Present && form.Status.Value == models.Cancelled) {
				return invalid("payment_status", "A cancelled order's payment can't be changed.")
			}
			if err := paymentValues(ctx, order, form, values); err != nil {
				return err
			}
		}
		if form.Status.Present && form.Status.Value == models.Cancelled {
			if err := cancelPayment(ctx, order); err != nil {
				return err
			}
		}

		return model.Update(ctx, &order, values)
	})
	if err != nil {
		return web.Fail(err)
	}

	if form.Status.Present {
		statusChanged(r, order, previous)
	}

	inertia.Flash(r, "toast", "Order "+order.Code+" updated.")

	return web.Back()
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}

// Find loads an order from the route, but only from the signed-in user's own
// shop, so staff never learn whether another shop's order exists.
func Find(r *web.Request) (models.Order, error) {
	user := models.CurrentUser(r)
	shopID := int64(0)
	if user.ShopID != nil {
		shopID = *user.ShopID
	}

	return model.Query[models.Order]().WhereEq("shop_id", shopID).FromRoute(r, "order")
}

// statusChanged tells the order's listeners (such as the customer's "ready"
// text) about the move. The order is already saved, so a failing listener is
// logged and never fails the counter's update.
func statusChanged(r *web.Request, order models.Order, previous models.OrderStatus) {
	err := event.Dispatch(r, events.OrderStatusChanged{
		OrderID:       order.ID,
		ShopID:        order.ShopID,
		Code:          order.Code,
		CustomerPhone: order.CustomerPhone,
		From:          previous,
		To:            order.Status,
	})
	if err != nil {
		slog.ErrorContext(r, "Order status listeners failed.", "order", order.ID, "error", err)
	}
}
