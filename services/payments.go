package services

import (
	"net/url"
	"strings"

	"go.laravel.com/config"
)

// Payments are the online wallets customers may pay with. The merchant keys
// are the platform's own for now (one eSewa and one Khalti merchant for every
// shop); each shop only switches the wallets on or off in Settings. Per-shop
// merchant keys are a later step.
type Payments struct {
	Esewa  Esewa
	Khalti Khalti
	// Production is APP_ENV=production: sandbox test values are refused
	// there, so no customer "pays" with test money for a real order.
	Production bool
}

// Esewa is eSewa ePay v2 (developer.esewa.com.np).
type Esewa struct {
	// Enabled is PAYMENTS_ESEWA_ENABLED (default false).
	Enabled bool
	// ProductCode is the merchant code eSewa gives (ESEWA_PRODUCT_CODE).
	ProductCode string
	// SecretKey signs the payment form and checks eSewa's answer
	// (ESEWA_SECRET_KEY).
	SecretKey string
	// FormURL is where the customer's browser posts the payment form
	// (ESEWA_FORM_URL, default the sandbox).
	FormURL string
	// StatusURL is the transaction status API (ESEWA_STATUS_URL, default the
	// sandbox).
	StatusURL string
}

// EsewaTestProductCode is the product code of eSewa's public sandbox.
const EsewaTestProductCode = "EPAYTEST"

// Ready reports whether eSewa is switched on and has its keys.
func (e Esewa) Ready() bool {
	return e.Enabled && e.ProductCode != "" && e.SecretKey != "" && e.FormURL != "" && e.StatusURL != ""
}

// UsesSandbox reports whether eSewa is set up with its public sandbox values
// or URLs, where no real money moves.
func (e Esewa) UsesSandbox() bool {
	return strings.EqualFold(e.ProductCode, EsewaTestProductCode) || sandboxHost(e.FormURL) || sandboxHost(e.StatusURL)
}

// Khalti is Khalti's web checkout, KPG-2 (docs.khalti.com).
type Khalti struct {
	// Enabled is PAYMENTS_KHALTI_ENABLED (default false).
	Enabled bool
	// SecretKey is the merchant's secret key (KHALTI_SECRET_KEY), sent as
	// "Authorization: Key <secret>".
	SecretKey string
	// BaseURL is the API root (KHALTI_BASE_URL, default the sandbox
	// https://dev.khalti.com/api/v2/).
	BaseURL string
}

// Ready reports whether Khalti is switched on and has its key.
func (k Khalti) Ready() bool {
	return k.Enabled && k.SecretKey != "" && k.BaseURL != ""
}

// UsesSandbox reports whether Khalti points at its sandbox.
func (k Khalti) UsesSandbox() bool {
	return sandboxHost(k.BaseURL)
}

// sandboxHost reports whether a provider URL is one of the published test
// hosts.
func sandboxHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Hostname()) {
	case "rc-epay.esewa.com.np", "rc.esewa.com.np", "uat.esewa.com.np", "dev.khalti.com", "a.khalti.com":
		return true
	}

	return false
}

func newPayments(env *config.Env) Payments {
	return Payments{
		Esewa: Esewa{
			Enabled:     env.Bool("PAYMENTS_ESEWA_ENABLED", false),
			ProductCode: strings.TrimSpace(env.String("ESEWA_PRODUCT_CODE", "")),
			SecretKey:   env.String("ESEWA_SECRET_KEY", ""),
			FormURL:     env.String("ESEWA_FORM_URL", "https://rc-epay.esewa.com.np/api/epay/main/v2/form"),
			StatusURL:   env.String("ESEWA_STATUS_URL", "https://uat.esewa.com.np/api/epay/transaction/status/"),
		},
		Khalti: Khalti{
			Enabled:   env.Bool("PAYMENTS_KHALTI_ENABLED", false),
			SecretKey: env.String("KHALTI_SECRET_KEY", ""),
			BaseURL:   env.String("KHALTI_BASE_URL", "https://dev.khalti.com/api/v2/"),
		},
		Production: strings.EqualFold(env.String("APP_ENV", "production"), "production"),
	}
}
