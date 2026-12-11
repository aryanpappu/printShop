package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrNotPayableOnline means an order can't take an online payment: it is
// already paid, cancelled, charged to an account, or was a counter order.
var ErrNotPayableOnline = errors.New("this order can't be paid online")

// ErrAmountMismatch means a provider confirmed a different amount from the
// one the order and the payment attempt hold.
var ErrAmountMismatch = errors.New("the amount paid doesn't match the order total")

// PayableOnline reports whether a customer may pay order online (eSewa,
// Khalti or the shop's QR): an online order that is still unpaid, not
// cancelled and not charged to a credit account.
func PayableOnline(order models.Order) bool {
	return order.Source != models.Counter &&
		order.PaymentStatus == models.Unpaid &&
		order.Status != models.Cancelled &&
		order.CreditAccountID == nil &&
		order.TotalPaisa > 0
}

// PaymentSettings loads a shop's payment and bill settings. A shop that has
// never saved them gets the zero value (nothing set), not an error.
func PaymentSettings(ctx context.Context, shopID int64) (models.ShopPaymentSettings, error) {
	settings, err := model.Query[models.ShopPaymentSettings]().WhereEq("shop_id", shopID).First(ctx)
	if errors.As(err, new(*db.NotFoundError)) {
		return models.ShopPaymentSettings{ShopID: shopID}, nil
	}

	return settings, err
}

// SavePaymentSettings writes some of a shop's payment settings, creating its
// row the first time.
func SavePaymentSettings(ctx context.Context, shopID int64, values db.Values) error {
	values["shop_id"] = shopID
	_, _, err := model.UpdateOrCreate[models.ShopPaymentSettings](ctx, db.Values{"shop_id": shopID}, values)

	return err
}

// markPaid settles a locked order: it must be called inside a transaction
// that holds the order's row lock.
func markPaid(ctx context.Context, order *models.Order, method string) error {
	return model.Update(ctx, order, db.Values{
		"payment_status": models.Paid,
		"payment_method": method,
		"paid_at":        date.Now(ctx),
	})
}

// StartOnlinePayment records a new payment attempt for an order at its
// current total. The order is locked so its total and state are read once.
func StartOnlinePayment(ctx context.Context, orderID uuid.UUID, provider models.PaymentProvider) (models.Payment, models.Order, error) {
	var payment models.Payment
	var order models.Order
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		order, err = model.Query[models.Order]().WhereEq("id", orderID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if !PayableOnline(order) {
			return ErrNotPayableOnline
		}

		id := uuid.New()
		payment = models.Payment{
			ID:          id,
			OrderID:     order.ID,
			ShopID:      order.ShopID,
			Provider:    provider,
			Reference:   id.String(),
			AmountPaisa: order.TotalPaisa,
			Status:      models.PaymentInitiated,
			RawResponse: db.JSON[map[string]any]{V: map[string]any{}},
		}

		return model.Create(ctx, &payment)
	})

	return payment, order, err
}

// PaymentOutcome is what confirming a payment did.
type PaymentOutcome string

const (
	// OutcomePaid: the payment was confirmed and the order is now paid.
	OutcomePaid PaymentOutcome = "paid"
	// OutcomeAlreadyDone: the payment had been confirmed before (a replayed
	// callback); nothing changed.
	OutcomeAlreadyDone PaymentOutcome = "already_done"
	// OutcomeDuplicate: money came in, but the order was already paid or
	// cancelled, so it needs a refund.
	OutcomeDuplicate PaymentOutcome = "duplicate"
	// OutcomePending: the provider hasn't settled it yet.
	OutcomePending PaymentOutcome = "pending"
	// OutcomeFailed: the provider says it failed, expired or was cancelled.
	OutcomeFailed PaymentOutcome = "failed"
)

// CompleteOnlinePayment marks the order paid once a provider has confirmed
// the payment for amountPaisa. It locks the order, then the payment, so two
// callbacks for the same payment (or two payments for one order) can't both
// mark it paid; a partial unique index on payments backs this up.
func CompleteOnlinePayment(ctx context.Context, paymentID uuid.UUID, providerRef string, amountPaisa int64, raw map[string]any) (PaymentOutcome, error) {
	var outcome PaymentOutcome
	err := db.Transaction(ctx, func(ctx context.Context) error {
		payment, err := model.Find[models.Payment](ctx, paymentID)
		if err != nil {
			return err
		}
		order, err := model.Query[models.Order]().WhereEq("id", payment.OrderID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		payment, err = model.Query[models.Payment]().WhereEq("id", paymentID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		switch payment.Status {
		case models.PaymentCompleted, models.PaymentDuplicate:
			outcome = OutcomeAlreadyDone

			return nil
		}

		if amountPaisa != payment.AmountPaisa {
			slog.WarnContext(ctx, "Online payment amount doesn't match the attempt.", "payment", payment.ID, "provider", payment.Provider, "want", payment.AmountPaisa, "got", amountPaisa)

			return ErrAmountMismatch
		}

		values := db.Values{"raw_response": db.JSON[map[string]any]{V: raw}, "completed_at": date.Now(ctx)}
		if providerRef != "" {
			values["provider_ref"] = providerRef
		}

		// The order may have been paid at the counter, paid another way, or
		// cancelled while the customer was on the provider's page. The money
		// still came in, so keep the record for a refund.
		if order.PaymentStatus == models.Paid || order.Status == models.Cancelled || order.TotalPaisa != amountPaisa {
			values["status"] = models.PaymentDuplicate
			outcome = OutcomeDuplicate
			slog.WarnContext(ctx, "Online payment for an order that can't take it; refund it in the merchant portal.", "payment", payment.ID, "order", order.ID, "provider", payment.Provider)

			return model.Update(ctx, &payment, values)
		}

		values["status"] = models.PaymentCompleted
		if err := model.Update(ctx, &payment, values); err != nil {
			return err
		}
		outcome = OutcomePaid

		method := models.MethodEsewa
		if payment.Provider == models.Khalti {
			method = models.MethodKhalti
		}

		return markPaid(ctx, &order, method)
	})

	return outcome, err
}

// FailOnlinePayment records that a provider said a payment failed, expired or
// was cancelled. A payment that was already confirmed is never touched.
func FailOnlinePayment(ctx context.Context, paymentID uuid.UUID, raw map[string]any) error {
	_, err := model.Query[models.Payment]().
		WhereEq("id", paymentID).
		WhereEq("status", models.PaymentInitiated).
		Update(ctx, db.Values{"status": models.PaymentFailed, "raw_response": db.JSON[map[string]any]{V: raw}})

	return err
}

// ClaimQRPayment records that the customer says they paid by scanning the
// shop's QR. It changes nothing once the order is paid, cancelled or already
// claimed, so tapping twice is harmless. It never marks the order paid:
// staff check their phone first.
func ClaimQRPayment(ctx context.Context, orderID uuid.UUID) (models.Order, error) {
	var order models.Order
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		order, err = model.Query[models.Order]().WhereEq("id", orderID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if !PayableOnline(order) {
			return ErrNotPayableOnline
		}
		if order.PaymentClaimedAt != nil {
			return nil
		}

		return model.Update(ctx, &order, db.Values{"payment_claimed_at": date.Now(ctx)})
	})

	return order, err
}

// paisaFromRupees reads an amount such as "100", "100.5", "100.50" or
// "1,000.0" as paisa without going through floating point.
func paisaFromRupees(s string) (int64, error) {
	var whole, frac int64
	digits := 0
	seenPoint := false
	if s == "" {
		return 0, fmt.Errorf("empty amount")
	}
	for _, r := range s {
		switch {
		case r == ',' && !seenPoint:
			continue
		case r == '.' && !seenPoint:
			seenPoint = true
		case r >= '0' && r <= '9' && !seenPoint:
			whole = whole*10 + int64(r-'0')
			if whole > 1e12 {
				return 0, fmt.Errorf("amount too large")
			}
		case r >= '0' && r <= '9' && seenPoint:
			digits++
			if digits > 2 {
				if r != '0' {
					return 0, fmt.Errorf("amount has fractions of a paisa")
				}
				continue
			}
			frac = frac*10 + int64(r-'0')
		default:
			return 0, fmt.Errorf("not an amount: %q", s)
		}
	}
	if digits == 1 {
		frac *= 10
	}

	return whole*100 + frac, nil
}

// rupeesString writes paisa as the amount eSewa expects: whole rupees as
// "150", otherwise with two decimals, "150.50".
func rupeesString(paisa int64) string {
	if paisa%100 == 0 {
		return fmt.Sprintf("%d", paisa/100)
	}

	return fmt.Sprintf("%d.%02d", paisa/100, paisa%100)
}

// nepalNow is the current instant in Nepal time.
func nepalNow(ctx context.Context) time.Time {
	return date.Now(ctx).In(ShopLocation)
}
