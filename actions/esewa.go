package actions

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"uuid"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// eSewa ePay v2 (developer.esewa.com.np/pages/Epay-V2): the customer's
// browser posts a signed form to eSewa; eSewa sends them back to our
// success URL with a base64 JSON answer that we check against the signature
// and then confirm with eSewa's status API before the order is marked paid.

// ErrSignatureMismatch means eSewa's answer wasn't signed with our secret key.
var ErrSignatureMismatch = errors.New("esewa: the answer's signature doesn't match")

// ErrSandboxInProduction means a wallet is set up with sandbox values while
// APP_ENV is production, where a test payment must never mark a real order
// paid.
var ErrSandboxInProduction = errors.New("online payments are set up with sandbox test values; switch to live merchant keys first")

// ErrProviderUnavailable means the provider couldn't be reached or gave an
// answer we couldn't read. Nothing is marked paid.
var ErrProviderUnavailable = errors.New("the payment provider couldn't be reached")

// EsewaSignedFields are the fields the payment form signs, in this order.
const EsewaSignedFields = "total_amount,transaction_uuid,product_code"

// EsewaSign is HMAC-SHA256 of message with secret, base64 encoded.
func EsewaSign(secret, message string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))

	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// EsewaField is one field of the payment form, kept in order.
type EsewaField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// EsewaForm builds the signed form for a payment attempt.
func EsewaForm(cfg services.Esewa, payment models.Payment, successURL, failureURL string) []EsewaField {
	total := rupeesString(payment.AmountPaisa)
	message := "total_amount=" + total + ",transaction_uuid=" + payment.Reference + ",product_code=" + cfg.ProductCode

	return []EsewaField{
		{"amount", total},
		{"tax_amount", "0"},
		{"product_service_charge", "0"},
		{"product_delivery_charge", "0"},
		{"total_amount", total},
		{"transaction_uuid", payment.Reference},
		{"product_code", cfg.ProductCode},
		{"success_url", successURL},
		{"failure_url", failureURL},
		{"signed_field_names", EsewaSignedFields},
		{"signature", EsewaSign(cfg.SecretKey, message)},
	}
}

// CheckLiveSetup refuses sandbox values in production.
func CheckLiveSetup(cfg services.Payments, provider models.PaymentProvider) error {
	if !cfg.Production {
		return nil
	}
	if (provider == models.Esewa && cfg.Esewa.UsesSandbox()) || (provider == models.Khalti && cfg.Khalti.UsesSandbox()) {
		return ErrSandboxInProduction
	}

	return nil
}

// EsewaAnswer is the decoded data eSewa adds to the success URL.
type EsewaAnswer struct {
	Fields          map[string]string
	TransactionUUID string
	TransactionCode string
	Status          string
	TotalPaisa      int64
}

// VerifyEsewaAnswer decodes the base64 data eSewa sent back and checks its
// signature over the fields it lists in signed_field_names.
func VerifyEsewaAnswer(cfg services.Esewa, data string) (EsewaAnswer, error) {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(data))
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(strings.TrimSpace(data))
	}
	if err != nil || len(decoded) > 8192 {
		return EsewaAnswer{}, fmt.Errorf("esewa: unreadable answer")
	}

	// Numbers keep the text eSewa signed ("1000.0" must not become "1000").
	raw := map[string]any{}
	decoder := json.NewDecoder(bytes.NewReader(decoded))
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil {
		return EsewaAnswer{}, fmt.Errorf("esewa: unreadable answer: %w", err)
	}
	fields := make(map[string]string, len(raw))
	for key, value := range raw {
		fields[key] = stringValue(value)
	}

	names := strings.Split(fields["signed_field_names"], ",")
	required := map[string]bool{"total_amount": false, "transaction_uuid": false, "product_code": false}
	parts := make([]string, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if _, ok := fields[name]; !ok || name == "" {
			return EsewaAnswer{}, ErrSignatureMismatch
		}
		if _, ok := required[name]; ok {
			required[name] = true
		}
		parts = append(parts, name+"="+fields[name])
	}
	for _, signed := range required {
		if !signed {
			return EsewaAnswer{}, ErrSignatureMismatch
		}
	}

	want := EsewaSign(cfg.SecretKey, strings.Join(parts, ","))
	if !hmac.Equal([]byte(want), []byte(fields["signature"])) {
		return EsewaAnswer{}, ErrSignatureMismatch
	}
	if fields["product_code"] != cfg.ProductCode {
		return EsewaAnswer{}, ErrSignatureMismatch
	}

	total, err := paisaFromRupees(fields["total_amount"])
	if err != nil {
		return EsewaAnswer{}, fmt.Errorf("esewa: %w", err)
	}

	return EsewaAnswer{
		Fields:          fields,
		TransactionUUID: fields["transaction_uuid"],
		TransactionCode: fields["transaction_code"],
		Status:          fields["status"],
		TotalPaisa:      total,
	}, nil
}

// EsewaStatus asks eSewa's status API how a payment attempt stands. It
// returns eSewa's status (such as COMPLETE, PENDING, NOT_FOUND or CANCELED),
// the amount it holds, its reference and the raw answer.
func EsewaStatus(ctx context.Context, cfg services.Esewa, payment models.Payment) (string, int64, string, map[string]any, error) {
	res, err := httpclient.Timeout(15*time.Second).
		AcceptJSON().
		QueryParam("product_code", cfg.ProductCode).
		QueryParam("total_amount", rupeesString(payment.AmountPaisa)).
		QueryParam("transaction_uuid", payment.Reference).
		Get(ctx, cfg.StatusURL)
	if err != nil {
		return "", 0, "", nil, fmt.Errorf("%w: %v", ErrProviderUnavailable, err)
	}

	raw, err := res.JSON[map[string]any]()
	if err != nil || res.ServerError() {
		return "", 0, "", nil, fmt.Errorf("%w: status %d", ErrProviderUnavailable, res.Status)
	}

	status := strings.ToUpper(stringValue(first(raw, "status")))
	if status == "" {
		return "", 0, "", raw, fmt.Errorf("%w: no status in the answer (status %d)", ErrProviderUnavailable, res.Status)
	}
	amount, _ := paisaFromRupees(stringValue(first(raw, "total_amount", "totalAmount")))
	if uuidValue := stringValue(first(raw, "transaction_uuid", "pid")); uuidValue != "" && uuidValue != payment.Reference {
		return "", 0, "", raw, fmt.Errorf("%w: the answer is for another transaction", ErrProviderUnavailable)
	}

	return status, amount, stringValue(first(raw, "ref_id", "refId")), raw, nil
}

// ConfirmEsewaPayment checks a payment attempt with eSewa's status API and
// settles it: paid on COMPLETE for the right amount, failed when eSewa says
// it never happened, and left as it is otherwise.
func ConfirmEsewaPayment(ctx context.Context, cfg services.Esewa, paymentID uuid.UUID, transactionCode string) (PaymentOutcome, error) {
	payment, err := model.Find[models.Payment](ctx, paymentID)
	if err != nil {
		return "", err
	}
	if payment.Status == models.PaymentCompleted || payment.Status == models.PaymentDuplicate {
		return OutcomeAlreadyDone, nil
	}

	status, amount, refID, raw, err := EsewaStatus(ctx, cfg, payment)
	if err != nil {
		slog.WarnContext(ctx, "eSewa status check failed.", "payment", payment.ID, "error", err)

		return OutcomePending, err
	}

	switch status {
	case "COMPLETE":
		if amount != payment.AmountPaisa {
			slog.WarnContext(ctx, "eSewa says a different amount was paid.", "payment", payment.ID, "want", payment.AmountPaisa, "got", amount)

			return OutcomePending, ErrAmountMismatch
		}
		ref := transactionCode
		if ref == "" {
			ref = refID
		}

		return CompleteOnlinePayment(ctx, payment.ID, ref, amount, raw)
	case "NOT_FOUND", "CANCELED", "CANCELLED", "FULL_REFUND", "PARTIAL_REFUND":
		if err := FailOnlinePayment(ctx, payment.ID, raw); err != nil {
			return "", err
		}

		return OutcomeFailed, nil
	default:
		// PENDING, AMBIGUOUS and anything new: wait and check again.
		return OutcomePending, nil
	}
}

func first(m map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := m[key]; ok && value != nil {
			return value
		}
	}

	return nil
}

// stringValue writes a JSON value the way it appeared: numbers without
// exponent or rounding noise where possible.
func stringValue(v any) string {
	switch value := v.(type) {
	case nil:
		return ""
	case string:
		return value
	case json.Number:
		return value.String()
	case float64:
		return strings.TrimSuffix(strings.TrimRight(fmt.Sprintf("%.2f", value), "0"), ".")
	case bool:
		if value {
			return "true"
		}

		return "false"
	default:
		return fmt.Sprint(value)
	}
}
