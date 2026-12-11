package services

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Retention Retention
	Uploads   Uploads
	SMS       SMS
	Demo      Demo
	// ShopDirectory lists the shops that take orders on the public home page
	// (SHOP_DIRECTORY, default off; always on in demo mode).
	ShopDirectory bool
	// SignupEnabled lets shops sign up themselves at /signup (SIGNUP_ENABLED,
	// default off, demo mode included). A new shop waits for a platform
	// admin's approval before customers can order.
	SignupEnabled bool
	// AuditLogDays is how long the activity log is kept (AUDIT_LOG_DAYS,
	// default 365). 0 keeps it forever.
	AuditLogDays int
	// Office converts Word and PowerPoint uploads to PDF (support/office).
	Office Office
	// Payments are the eSewa and Khalti settings (services/payments.go).
	Payments Payments
}

// Office is the LibreOffice conversion of Word and PowerPoint files.
type Office struct {
	// Enabled accepts .docx, .pptx, .doc, .ppt, .odt and .odp uploads
	// (OFFICE_CONVERSION, default true). Off, they are refused with a
	// message asking for a PDF.
	Enabled bool
	// Binary is the LibreOffice program (SOFFICE_PATH, default soffice,
	// looked up on PATH).
	Binary string
	// Timeout is the longest one conversion may run before it is killed
	// (OFFICE_TIMEOUT_SECONDS, default 120).
	Timeout time.Duration
}

// Retention says how long customers' files are kept (see commands/cleanup.go).
type Retention struct {
	// OrphanHours is how long an upload that never made it onto an order is
	// kept before it is deleted (UPLOAD_ORPHAN_HOURS, default 24).
	OrphanHours int
	// Days is how long the files of collected or cancelled orders are kept
	// before they are purged (UPLOAD_RETENTION_DAYS, default 7).
	Days int
}

// Uploads caps how much anonymous customers can store, so a script can't
// fill the disk.
type Uploads struct {
	// IPDailyBytes is how much one IP address may upload in a day
	// (UPLOAD_IP_DAILY_MB, default 500).
	IPDailyBytes int64
	// ShopDailyBytes is how much one shop may receive in a day
	// (UPLOAD_SHOP_DAILY_MB, default 5000).
	ShopDailyBytes int64
	// MinFreeBytes is the free disk space below which uploads are refused
	// (UPLOAD_MIN_FREE_MB, default 1024). 0 turns the check off.
	MinFreeBytes int64
}

// SMS holds the settings for the senders Chhapo adds beside the framework's
// own (log and telnyx).
type SMS struct {
	// Sender is SMS_SENDER as configured, such as "telnyx" or "sparrow".
	Sender string
	// AllowInternational lets customers with a number outside Nepal be
	// texted (SMS_ALLOW_INTERNATIONAL, default false), which the shop pays
	// for.
	AllowInternational bool
	Sparrow            Sparrow
}

// Sparrow is Sparrow SMS (sparrowsms.com), a Nepali gateway.
type Sparrow struct {
	// Token is the API token (SPARROW_TOKEN).
	Token string
	// From is the sender identity Sparrow gave the account (SPARROW_FROM).
	From string
	// URL is the send endpoint (SPARROW_URL), only changed in tests.
	URL string
}

// Demo is the public demo: a shop with sample orders and logins anyone may
// use, reset every night by demo:reset.
type Demo struct {
	// Enabled is DEMO_MODE.
	Enabled bool
	// OwnerEmail and StaffEmail are the demo shop's logins (SEED_OWNER_EMAIL,
	// default owner@chhapo.test, and DEMO_STAFF_EMAIL, default
	// staff@chhapo.test).
	OwnerEmail string
	StaffEmail string
	// Password is both logins' password (SEED_OWNER_PASSWORD). It defaults
	// to "password" only in demo mode and outside production.
	Password string
}

// DemoShopSlug is the demo shop's address, /s/demo.
const DemoShopSlug = "demo"

// IsDemoLogin reports whether email is one of the demo shop's public logins
// while demo mode is on.
func (d Demo) IsDemoLogin(email string) bool {
	email = strings.ToLower(strings.TrimSpace(email))

	return d.Enabled && email != "" && (email == d.OwnerEmail || email == d.StaffEmail)
}

func New(env *config.Env, app *laravel.App) Services {
	demo := env.Bool("DEMO_MODE", false)
	production := strings.EqualFold(env.String("APP_ENV", "production"), "production")

	password := env.String("SEED_OWNER_PASSWORD", "")
	if password == "" && (demo || !production) {
		password = "password"
	}

	return Services{
		Retention: Retention{
			OrphanHours: max(env.Int("UPLOAD_ORPHAN_HOURS", 24), 1),
			Days:        max(env.Int("UPLOAD_RETENTION_DAYS", 7), 0),
		},
		Uploads: Uploads{
			IPDailyBytes:   megabytes(env.Int("UPLOAD_IP_DAILY_MB", 500)),
			ShopDailyBytes: megabytes(env.Int("UPLOAD_SHOP_DAILY_MB", 5000)),
			MinFreeBytes:   megabytes(env.Int("UPLOAD_MIN_FREE_MB", 1024)),
		},
		SMS: SMS{
			Sender:             strings.ToLower(env.String("SMS_SENDER", "log")),
			AllowInternational: env.Bool("SMS_ALLOW_INTERNATIONAL", false),
			Sparrow: Sparrow{
				Token: env.String("SPARROW_TOKEN", ""),
				From:  env.String("SPARROW_FROM", ""),
				URL:   env.String("SPARROW_URL", "https://api.sparrowsms.com/v2/sms/"),
			},
		},
		Demo: Demo{
			Enabled:    demo,
			OwnerEmail: strings.ToLower(strings.TrimSpace(env.String("SEED_OWNER_EMAIL", "owner@chhapo.test"))),
			StaffEmail: strings.ToLower(strings.TrimSpace(env.String("DEMO_STAFF_EMAIL", "staff@chhapo.test"))),
			Password:   password,
		},
		ShopDirectory: demo || env.Bool("SHOP_DIRECTORY", false),
		SignupEnabled: env.Bool("SIGNUP_ENABLED", false),
		AuditLogDays:  max(env.Int("AUDIT_LOG_DAYS", 365), 0),
		Payments:      newPayments(env),
		Office: Office{
			Enabled: env.Bool("OFFICE_CONVERSION", true),
			Binary:  env.String("SOFFICE_PATH", "soffice"),
			Timeout: time.Duration(min(max(env.Int("OFFICE_TIMEOUT_SECONDS", 120), 10), 900)) * time.Second,
		},
	}
}

func megabytes(mb int) int64 {
	return int64(max(mb, 0)) << 20
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
