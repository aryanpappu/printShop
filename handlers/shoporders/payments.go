package shoporders

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions"
	"app/models"
)

// paymentValues works out what marking a locked order paid or unpaid
// changes. Marking it paid records when and how (the method staff picked,
// else Fonepay when the customer said they paid by QR, else cash). Payments
// that came through eSewa or Khalti, or a charge to a credit account, can't
// be undone here: an online payment is refunded in the provider's merchant
// portal, and an account charge is taken off on the order page.
func paymentValues(ctx context.Context, order models.Order, form UpdateOrder, values db.Values) error {
	next := form.PaymentStatus.Value
	if next == order.PaymentStatus && !form.PaymentMethod.Present {
		return nil
	}

	switch order.PaymentMethod {
	case models.MethodEsewa, models.MethodKhalti:
		if order.PaymentStatus == models.Paid {
			return invalid("payment_status", "This order was paid online. Refund it in the eSewa or Khalti merchant portal instead.")
		}
	case models.MethodAccount:
		if order.PaymentStatus == models.Paid {
			return invalid("payment_status", "This order is on a credit account. Take it off the account first.")
		}
	}

	values["payment_status"] = next
	if next == models.Unpaid {
		values["paid_at"] = nil
		values["payment_method"] = models.MethodCounter

		return nil
	}

	method := models.MethodCash
	switch {
	case form.PaymentMethod.Present:
		method = form.PaymentMethod.Value
	case order.PaymentClaimedAt != nil:
		method = models.MethodFonepay
	}
	values["payment_method"] = method
	if order.PaymentStatus != models.Paid || order.PaidAt == nil {
		values["paid_at"] = date.Now(ctx)
	}

	return nil
}

// cancelPayment credits the account of an order that was on one when it's
// cancelled. The user is the staff member who cancelled it.
func cancelPayment(ctx context.Context, order models.Order) error {
	var userID *int64
	if user := models.CurrentUser(ctx); user != nil {
		userID = new(user.ID)
	}

	return actions.OrderCancelled(ctx, order, userID)
}
