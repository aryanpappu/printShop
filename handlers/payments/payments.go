// Package payments is how customers pay for an online order from its status
// page: by scanning the shop's own Fonepay/bank QR and tapping "I've paid"
// (staff then check their phone and mark it paid), or online through eSewa
// or Khalti, which mark it paid only after the provider confirms it.
package payments

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"uuid"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/files"
)

// CustomerPayment is what the order status page needs to offer payment.
type CustomerPayment struct {
	// Payable is true while the customer may still pay online.
	Payable bool `json:"payable"`
	// QR is true when the shop has uploaded its payment QR.
	QR        bool       `json:"qr"`
	QRURL     string     `json:"qr_url"`
	ClaimedAt *time.Time `json:"claimed_at"`
	Esewa     bool       `json:"esewa"`
	Khalti    bool       `json:"khalti"`
	// Checking is true when an eSewa or Khalti payment was started in the
	// last hour and not settled yet, so the page offers "Check payment".
	Checking bool `json:"checking"`
	// Method is how a paid order was paid, such as CASH or ESEWA.
	Method     string `json:"method"`
	ReceiptURL string `json:"receipt_url"`
}

// ForCustomer is the payment part of an order's status page, as an Inertia
// prop that loads when the page renders (and on each poll):
//
//	"payment": payments.ForCustomer(order),
func ForCustomer(order models.Order) func(context.Context) (CustomerPayment, error) {
	return func(ctx context.Context) (CustomerPayment, error) {
		return forCustomer(ctx, order)
	}
}

func forCustomer(r context.Context, order models.Order) (CustomerPayment, error) {
	result := CustomerPayment{Payable: actions.PayableOnline(order), ClaimedAt: order.PaymentClaimedAt, Method: order.PaymentMethod}

	settings, err := actions.PaymentSettings(r, order.ShopID)
	if err != nil {
		return result, err
	}

	if order.PaymentStatus == models.Paid && order.Status != models.Cancelled {
		result.ReceiptURL, err = urls.Route(r, "receipts.customer", "order", order.ID)
		if err != nil {
			return result, err
		}
	}
	if !result.Payable {
		return result, nil
	}

	if settings.HasQR() {
		result.QR = true
		result.QRURL, err = urls.Route(r, "payments.qr", "order", order.ID)
		if err != nil {
			return result, err
		}
	}

	cfg := services.From(r).Payments
	result.Esewa = settings.EsewaEnabled && cfg.Esewa.Ready() && actions.CheckLiveSetup(cfg, models.Esewa) == nil
	result.Khalti = settings.KhaltiEnabled && cfg.Khalti.Ready() && actions.CheckLiveSetup(cfg, models.Khalti) == nil &&
		order.TotalPaisa >= actions.KhaltiMinimumPaisa

	checking, err := model.Query[models.Payment]().
		WhereEq("order_id", order.ID).
		WhereEq("status", models.PaymentInitiated).
		WhereGe("created_at", date.Now(r).Add(-time.Hour)).
		Exists(r)
	if err != nil {
		return result, err
	}
	result.Checking = checking

	return result, nil
}

// Claim records that the customer says they paid by scanning the shop's QR.
// Staff see "Customer says paid" and check their phone; nothing is marked
// paid here.
func Claim(r *web.Request) *web.Response {
	order, err := customerOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := throttle(r, "claim", order.ID); err != nil {
		return web.Fail(err)
	}

	settings, err := actions.PaymentSettings(r, order.ShopID)
	if err != nil {
		return web.Fail(err)
	}
	if !settings.HasQR() {
		return web.Invalid("payment", "This shop doesn't take QR payments here. Please pay at the counter.")
	}

	if _, err := actions.ClaimQRPayment(r, order.ID); errors.Is(err, actions.ErrNotPayableOnline) {
		return web.Invalid("payment", "This order doesn't need paying now. Reload to see where it is.")
	} else if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "payment", "claimed")

	return web.RedirectRoute("orders.show", "order", order.ID)
}

// QR sends the shop's payment QR image for an order that is still to be
// paid. The image lives on the private disk and is only served this way.
func QR(r *web.Request) *web.Response {
	order, err := customerOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	if !actions.PayableOnline(order) {
		return web.Abort(http.StatusNotFound)
	}

	return serveQR(r, order.ShopID)
}

// serveQR sends a shop's QR image, or 404 when it has none.
func serveQR(r *web.Request, shopID int64) *web.Response {
	settings, err := actions.PaymentSettings(r, shopID)
	if err != nil {
		return web.Fail(err)
	}
	if !settings.HasQR() {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(files.Disk(r), *settings.QRPath).
		WithHeader("Content-Type", settings.QRContentType).
		WithHeader("Cache-Control", "private, no-store").
		WithHeader("X-Content-Type-Options", "nosniff")
}

// StaffQR shows the owner the QR they uploaded, in Settings.
func StaffQR(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	return serveQR(r, shop.ID)
}

// customerOrder loads the order in the route. Its random ID is the
// customer's only key, as on the status page.
func customerOrder(r *web.Request) (models.Order, error) {
	return model.Query[models.Order]().FromRoute(r, "order")
}

// throttle limits payment actions per address and per order, so a script
// can't hammer the providers or the shop's queue.
func throttle(r *web.Request, action string, orderID uuid.UUID) error {
	if _, err := rate.Attempt(r, "payments:"+action+":ip:"+r.IP(), rate.PerMinute(10), rate.PerHour(60)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return tooMany.On("payment", "Too many tries. Please wait :seconds seconds and try again.")
		}

		return err
	}
	if _, err := rate.Attempt(r, "payments:"+action+":order:"+orderID.String(), rate.PerHour(20)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return tooMany.On("payment", "Too many tries for this order. Please wait :seconds seconds, or pay at the counter.")
		}

		return err
	}

	return nil
}

// absoluteRoute builds a route's address on APP_URL's scheme and host, which
// is where the provider must send the customer back to.
func absoluteRoute(r *web.Request, name string, params ...any) (string, error) {
	link, err := urls.Route(r, name, params...)
	if err != nil {
		return "", err
	}

	root, err := url.Parse(config.From(r).App.URL)
	if err != nil || root.Scheme == "" || root.Host == "" {
		return link, nil
	}
	parsed, err := url.Parse(link)
	if err != nil {
		return "", err
	}
	parsed.Scheme, parsed.Host = root.Scheme, root.Host

	return parsed.String(), nil
}

// finish sends the customer back to their order with what happened.
func finish(r *web.Request, orderID uuid.UUID, outcome actions.PaymentOutcome, err error) *web.Response {
	notice := string(outcome)
	switch {
	case errors.Is(err, actions.ErrAmountMismatch), errors.Is(err, actions.ErrSignatureMismatch):
		notice = "mismatch"
	case errors.Is(err, actions.ErrProviderUnavailable):
		notice = "unconfirmed"
	case err != nil:
		slog.ErrorContext(r, "Confirming an online payment failed.", "order", orderID, "error", err)
		notice = "unconfirmed"
	}
	inertia.Flash(r, "payment", notice)

	return web.RedirectRoute("orders.show", "order", orderID)
}

// paymentFromRoute loads a payment attempt by the ID in the route.
func paymentFromRoute(r *web.Request, provider models.PaymentProvider) (models.Payment, error) {
	id, err := uuid.Parse(r.PathValue("payment"))
	if err != nil {
		return models.Payment{}, &web.Error{Status: http.StatusNotFound}
	}

	return model.Query[models.Payment]().WhereEq("id", id).WhereEq("provider", provider).First(r)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
