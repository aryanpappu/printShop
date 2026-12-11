package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// Khalti web checkout, KPG-2 (docs.khalti.com/khalti-epayment): the server
// starts a payment with the secret key and gets a pidx and a payment_url to
// send the customer to. Khalti sends them back to our return URL, and only a
// lookup by pidx (never the return URL's own query) decides whether the order
// is paid.

// KhaltiMinimumPaisa is the smallest amount Khalti accepts (Rs 10).
const KhaltiMinimumPaisa = 1000

// ErrBelowKhaltiMinimum means the order is under Khalti's Rs 10 minimum.
var ErrBelowKhaltiMinimum = errors.New("khalti takes payments of Rs 10 or more")

func khalti(cfg services.Khalti) *httpclient.Client {
	return httpclient.BaseURL(strings.TrimSuffix(cfg.BaseURL, "/")+"/").
		Header("Authorization", "Key "+cfg.SecretKey).
		AcceptJSON().
		Timeout(15 * time.Second)
}

type khaltiInitiateAnswer struct {
	Pidx       string `json:"pidx"`
	PaymentURL string `json:"payment_url"`
	ExpiresAt  string `json:"expires_at"`
}

// KhaltiStart asks Khalti to start a payment for an attempt and returns the
// address to send the customer to. The pidx is saved on the attempt.
func KhaltiStart(ctx context.Context, cfg services.Khalti, payment models.Payment, order models.Order, shopName, returnURL, websiteURL string, production bool) (string, error) {
	if payment.AmountPaisa < KhaltiMinimumPaisa {
		return "", ErrBelowKhaltiMinimum
	}

	body := map[string]any{
		"return_url":          returnURL,
		"website_url":         websiteURL,
		"amount":              payment.AmountPaisa,
		"purchase_order_id":   payment.Reference,
		"purchase_order_name": truncate("Order "+order.Code+" at "+shopName, 100),
	}

	res, err := khalti(cfg).JSON(body).Post(ctx, "epayment/initiate/")
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrProviderUnavailable, err)
	}
	if !res.Successful() {
		slog.WarnContext(ctx, "Khalti refused to start a payment.", "payment", payment.ID, "status", res.Status)

		return "", fmt.Errorf("%w: status %d", ErrProviderUnavailable, res.Status)
	}

	answer, err := res.JSON[khaltiInitiateAnswer]()
	if err != nil || answer.Pidx == "" || len(answer.Pidx) > 64 {
		return "", fmt.Errorf("%w: unreadable answer", ErrProviderUnavailable)
	}
	if !safeRedirect(answer.PaymentURL, production) {
		return "", fmt.Errorf("%w: unexpected payment address", ErrProviderUnavailable)
	}

	_, err = model.Query[models.Payment]().WhereEq("id", payment.ID).Update(ctx, db.Values{
		"provider_ref": answer.Pidx,
		"raw_response": db.JSON[map[string]any]{V: map[string]any{"pidx": answer.Pidx, "expires_at": answer.ExpiresAt}},
	})
	if err != nil {
		return "", err
	}

	return answer.PaymentURL, nil
}

// safeRedirect accepts only an absolute http(s) address (https in
// production) to send the customer to.
func safeRedirect(raw string, production bool) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil {
		return false
	}

	return u.Scheme == "https" || (!production && u.Scheme == "http")
}

type khaltiLookupAnswer struct {
	Pidx          string `json:"pidx"`
	TotalAmount   int64  `json:"total_amount"`
	Status        string `json:"status"`
	TransactionID string `json:"transaction_id"`
	Fee           int64  `json:"fee"`
	Refunded      bool   `json:"refunded"`
}

// ConfirmKhaltiPayment looks a payment up at Khalti by its pidx and settles
// it: paid only on Completed for the full amount, failed on Expired or User
// canceled, and left as it is otherwise.
func ConfirmKhaltiPayment(ctx context.Context, cfg services.Khalti, paymentID uuid.UUID) (PaymentOutcome, error) {
	payment, err := model.Find[models.Payment](ctx, paymentID)
	if err != nil {
		return "", err
	}
	if payment.Status == models.PaymentCompleted || payment.Status == models.PaymentDuplicate {
		return OutcomeAlreadyDone, nil
	}
	if payment.ProviderRef == nil {
		return OutcomePending, nil
	}

	res, err := khalti(cfg).JSON(map[string]string{"pidx": *payment.ProviderRef}).Post(ctx, "epayment/lookup/")
	if err != nil {
		slog.WarnContext(ctx, "Khalti lookup failed.", "payment", payment.ID, "error", err)

		return OutcomePending, fmt.Errorf("%w: %v", ErrProviderUnavailable, err)
	}
	// Khalti answers 400 for expired and cancelled payments, with the same
	// body; anything else that isn't 2xx is an outage or a bad key.
	answer, decodeErr := res.JSON[khaltiLookupAnswer]()
	if res.ServerError() || decodeErr != nil || answer.Status == "" {
		slog.WarnContext(ctx, "Khalti lookup gave no answer.", "payment", payment.ID, "status", res.Status)

		return OutcomePending, fmt.Errorf("%w: status %d", ErrProviderUnavailable, res.Status)
	}
	if answer.Pidx != *payment.ProviderRef {
		return OutcomePending, fmt.Errorf("%w: the answer is for another payment", ErrProviderUnavailable)
	}

	raw := map[string]any{
		"pidx":           answer.Pidx,
		"status":         answer.Status,
		"total_amount":   answer.TotalAmount,
		"transaction_id": answer.TransactionID,
		"fee":            answer.Fee,
		"refunded":       answer.Refunded,
	}

	switch answer.Status {
	case "Completed":
		if answer.TotalAmount != payment.AmountPaisa {
			slog.WarnContext(ctx, "Khalti says a different amount was paid.", "payment", payment.ID, "want", payment.AmountPaisa, "got", answer.TotalAmount)

			return OutcomePending, ErrAmountMismatch
		}

		return CompleteOnlinePayment(ctx, payment.ID, answer.Pidx, answer.TotalAmount, raw)
	case "Expired", "User canceled", "Failed", "Refunded":
		if err := FailOnlinePayment(ctx, payment.ID, raw); err != nil {
			return "", err
		}

		return OutcomeFailed, nil
	default:
		// Pending, Initiated, Partially Refunded: Khalti says to hold these.
		return OutcomePending, nil
	}
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}

	return string(runes[:n])
}
