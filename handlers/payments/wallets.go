package payments

import (
	"bytes"
	"crypto/rand"
	"errors"
	"html/template"
	"log/slog"
	"net/url"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

// startable checks that a wallet may take a payment for order right now.
func startable(r *web.Request, order models.Order, provider models.PaymentProvider) *web.Response {
	settings, err := actions.PaymentSettings(r, order.ShopID)
	if err != nil {
		return web.Fail(err)
	}
	cfg := services.From(r).Payments

	enabled := (provider == models.Esewa && settings.EsewaEnabled && cfg.Esewa.Ready()) ||
		(provider == models.Khalti && settings.KhaltiEnabled && cfg.Khalti.Ready())
	if !enabled {
		return web.Invalid("payment", "This way of paying isn't available. Please pay at the counter.")
	}
	if err := actions.CheckLiveSetup(cfg, provider); err != nil {
		slog.ErrorContext(r, "Online payment refused: sandbox values in production.", "provider", provider)

		return web.Invalid("payment", "Online payment isn't available right now. Please pay at the counter.")
	}
	if !actions.PayableOnline(order) {
		return web.Invalid("payment", "This order doesn't need paying now. Reload to see where it is.")
	}

	return nil
}

// StartEsewa records a payment attempt and sends the customer to a page
// that posts the signed form to eSewa.
func StartEsewa(r *web.Request) *web.Response {
	order, err := customerOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := throttle(r, "start", order.ID); err != nil {
		return web.Fail(err)
	}
	if res := startable(r, order, models.Esewa); res != nil {
		return res
	}

	payment, _, err := actions.StartOnlinePayment(r, order.ID, models.Esewa)
	if errors.Is(err, actions.ErrNotPayableOnline) {
		return web.Invalid("payment", "This order doesn't need paying now. Reload to see where it is.")
	}
	if err != nil {
		return web.Fail(err)
	}

	link, err := urls.Route(r, "payments.esewa.form", "payment", payment.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Location(link)
}

var esewaPage = template.Must(template.New("esewa").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<title>Paying with eSewa</title>
<style>
body { font-family: system-ui, sans-serif; margin: 0; min-height: 100vh; display: grid; place-items: center; background: #f6f7f5; color: #1c2b2c; }
main { max-width: 22rem; padding: 2rem 1.5rem; text-align: center; }
button { font: inherit; font-weight: 600; padding: .8rem 1.4rem; border: 0; border-radius: 999px; background: #41a124; color: #fff; cursor: pointer; }
p { line-height: 1.5; }
</style>
</head>
<body>
<main>
<p>Taking you to eSewa to pay <strong>Rs {{.Amount}}</strong> for order {{.Code}}…</p>
<form id="esewa" method="post" action="{{.Action}}">
{{range .Fields}}<input type="hidden" name="{{.Name}}" value="{{.Value}}">
{{end}}<button type="submit">Continue to eSewa</button>
</form>
</main>
<script nonce="{{.Nonce}}">document.getElementById('esewa').submit();</script>
</body>
</html>`))

// EsewaForm is the page that posts the signed payment form to eSewa. It has
// its own Content-Security-Policy, which lets this one form go to eSewa's
// address and nothing else leave the page.
func EsewaForm(r *web.Request) *web.Response {
	payment, err := paymentFromRoute(r, models.Esewa)
	if err != nil {
		return web.Fail(err)
	}
	order, err := model.Find[models.Order](r, payment.OrderID)
	if err != nil {
		return web.Fail(err)
	}
	if payment.Status != models.PaymentInitiated || !actions.PayableOnline(order) {
		return web.RedirectRoute("orders.show", "order", order.ID)
	}

	cfg := services.From(r).Payments.Esewa
	action, err := url.Parse(cfg.FormURL)
	if err != nil || action.Host == "" {
		return web.Fail(errors.New("ESEWA_FORM_URL isn't a valid address"))
	}

	success, err := absoluteRoute(r, "payments.esewa.success", "payment", payment.ID)
	if err != nil {
		return web.Fail(err)
	}
	failure, err := absoluteRoute(r, "payments.esewa.failure", "payment", payment.ID)
	if err != nil {
		return web.Fail(err)
	}

	nonce := rand.Text()
	var page bytes.Buffer
	err = esewaPage.Execute(&page, map[string]any{
		"Amount": strings.TrimPrefix(npr(payment.AmountPaisa), "Rs "),
		"Code":   order.Code,
		"Action": cfg.FormURL,
		"Fields": actions.EsewaForm(cfg, payment, success, failure),
		"Nonce":  nonce,
	})
	if err != nil {
		return web.Fail(err)
	}

	csp := "default-src 'none'; script-src 'nonce-" + nonce + "'; style-src 'unsafe-inline'; " +
		"form-action " + action.Scheme + "://" + action.Host + "; base-uri 'none'; frame-ancestors 'none'"

	return web.HTML(page.String()).
		WithHeader("Content-Security-Policy", csp).
		WithHeader("Cache-Control", "no-store")
}

// EsewaSuccess is where eSewa sends the customer after paying. Its data is
// checked against our signature, then confirmed with eSewa's status API
// before the order is marked paid.
func EsewaSuccess(r *web.Request) *web.Response {
	payment, err := paymentFromRoute(r, models.Esewa)
	if err != nil {
		return web.Fail(err)
	}
	cfg := services.From(r).Payments.Esewa

	answer, err := actions.VerifyEsewaAnswer(cfg, r.URL.Query().Get("data"))
	if err != nil {
		slog.WarnContext(r, "eSewa success answer refused.", "payment", payment.ID, "error", err)

		return finish(r, payment.OrderID, "", actions.ErrSignatureMismatch)
	}
	if answer.TransactionUUID != payment.Reference {
		slog.WarnContext(r, "eSewa answer is for another transaction.", "payment", payment.ID)

		return finish(r, payment.OrderID, "", actions.ErrSignatureMismatch)
	}
	if answer.TotalPaisa != payment.AmountPaisa {
		return finish(r, payment.OrderID, "", actions.ErrAmountMismatch)
	}

	outcome, err := actions.ConfirmEsewaPayment(r, cfg, payment.ID, answer.TransactionCode)

	return finish(r, payment.OrderID, outcome, err)
}

// EsewaFailure is where eSewa sends the customer when they cancel or the
// payment fails. eSewa's status API, not this visit, decides what happened.
func EsewaFailure(r *web.Request) *web.Response {
	payment, err := paymentFromRoute(r, models.Esewa)
	if err != nil {
		return web.Fail(err)
	}

	outcome, err := actions.ConfirmEsewaPayment(r, services.From(r).Payments.Esewa, payment.ID, "")
	if err == nil && outcome == actions.OutcomePending {
		outcome = actions.OutcomeFailed
	}

	return finish(r, payment.OrderID, outcome, err)
}

// StartKhalti starts a Khalti payment on the server and sends the customer
// to Khalti's payment page.
func StartKhalti(r *web.Request) *web.Response {
	order, err := customerOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := throttle(r, "start", order.ID); err != nil {
		return web.Fail(err)
	}
	if res := startable(r, order, models.Khalti); res != nil {
		return res
	}
	if order.TotalPaisa < actions.KhaltiMinimumPaisa {
		return web.Invalid("payment", "Khalti takes payments of Rs 10 or more. Please pay at the counter.")
	}
	shop, err := model.Find[models.Shop](r, order.ShopID)
	if err != nil {
		return web.Fail(err)
	}

	payment, _, err := actions.StartOnlinePayment(r, order.ID, models.Khalti)
	if errors.Is(err, actions.ErrNotPayableOnline) {
		return web.Invalid("payment", "This order doesn't need paying now. Reload to see where it is.")
	}
	if err != nil {
		return web.Fail(err)
	}

	returnURL, err := absoluteRoute(r, "payments.khalti.return", "payment", payment.ID)
	if err != nil {
		return web.Fail(err)
	}
	website, err := absoluteRoute(r, "home")
	if err != nil {
		return web.Fail(err)
	}

	cfg := services.From(r).Payments
	link, err := actions.KhaltiStart(r, cfg.Khalti, payment, order, shop.Name, returnURL, website, cfg.Production)
	if err != nil {
		slog.WarnContext(r, "Couldn't start a Khalti payment.", "payment", payment.ID, "error", err)
		_ = actions.FailOnlinePayment(r, payment.ID, map[string]any{"error": "initiate failed"})

		return web.Invalid("payment", "Khalti isn't answering right now. Please try again in a minute, or pay at the counter.")
	}

	return inertia.Location(link)
}

// KhaltiReturn is where Khalti sends the customer back. Only a lookup by the
// payment's own pidx decides the outcome; the query string is never trusted.
func KhaltiReturn(r *web.Request) *web.Response {
	payment, err := paymentFromRoute(r, models.Khalti)
	if err != nil {
		return web.Fail(err)
	}
	if pidx := r.URL.Query().Get("pidx"); pidx != "" && (payment.ProviderRef == nil || pidx != *payment.ProviderRef) {
		slog.WarnContext(r, "Khalti return for another pidx.", "payment", payment.ID)

		return finish(r, payment.OrderID, "", actions.ErrSignatureMismatch)
	}

	outcome, err := actions.ConfirmKhaltiPayment(r, services.From(r).Payments.Khalti, payment.ID)

	return finish(r, payment.OrderID, outcome, err)
}

// Check asks the provider again about the order's latest unsettled online
// payment, for when the customer came back before it was confirmed.
func Check(r *web.Request) *web.Response {
	order, err := customerOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := throttle(r, "check", order.ID); err != nil {
		return web.Fail(err)
	}

	payment, err := model.Query[models.Payment]().
		WhereEq("order_id", order.ID).
		WhereEq("status", models.PaymentInitiated).
		Latest("created_at").
		First(r)
	if err != nil {
		return web.RedirectRoute("orders.show", "order", order.ID)
	}

	cfg := services.From(r).Payments
	var outcome actions.PaymentOutcome
	if payment.Provider == models.Khalti {
		outcome, err = actions.ConfirmKhaltiPayment(r, cfg.Khalti, payment.ID)
	} else {
		outcome, err = actions.ConfirmEsewaPayment(r, cfg.Esewa, payment.ID, "")
	}

	return finish(r, order.ID, outcome, err)
}

// npr writes paisa as rupees, such as "Rs 1,234.50".
func npr(paisa int64) string {
	rupees := paisa / 100
	digits := itoa(rupees)
	// Indian grouping: 12,34,567.
	if len(digits) > 3 {
		head, tail := digits[:len(digits)-3], digits[len(digits)-3:]
		groups := []string{}
		for len(head) > 2 {
			groups = append([]string{head[len(head)-2:]}, groups...)
			head = head[:len(head)-2]
		}
		if head != "" {
			groups = append([]string{head}, groups...)
		}
		digits = strings.Join(append(groups, tail), ",")
	}
	if paisa%100 != 0 {
		digits += "." + itoa(100 + paisa%100)[1:]
	}

	return "Rs " + digits
}
