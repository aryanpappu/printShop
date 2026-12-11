// Package security holds the HTTP hardening middleware for Chhapo's pages:
// browser security headers and the per-IP limit on placing orders.
package security

import (
	"crypto/rand"
	"errors"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/rate"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// PermissionsPolicy switches off browser features no Chhapo page uses.
const PermissionsPolicy = "camera=(), microphone=(), geolocation=(), payment=(), usb=(), serial=(), bluetooth=(), browsing-topics=()"

// Headers adds the browser security headers the framework's global
// SecurityHeaders middleware doesn't (that one already sends
// X-Frame-Options: SAMEORIGIN and X-Content-Type-Options: nosniff):
//
//   - Content-Security-Policy, with a fresh nonce per request that the Vite
//     tags in the page carry, so only the app's own scripts run;
//   - Referrer-Policy and Permissions-Policy;
//   - Strict-Transport-Security, only when APP_URL is https.
//
// It runs in the web middleware group, outside the Inertia middleware, so
// the nonce is in the context when the page renders. A header the handler
// set itself is kept.
type Headers struct{}

func (Headers) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := rand.Text()

	res := next(r.WithContext(vite.WithCSPNonce(r.Context(), nonce)))

	dev := ""
	if hot, ok := vite.From(r).HotURL(); ok {
		dev = origin(hot)
	}

	set := func(name, value string) {
		if res.Header.Get(name) == "" {
			res.Header.Set(name, value)
		}
	}

	set("Content-Security-Policy", ContentSecurityPolicy(nonce, dev))
	set("Referrer-Policy", "strict-origin-when-cross-origin")
	set("Permissions-Policy", PermissionsPolicy)
	set("X-Content-Type-Options", "nosniff")
	set("X-Frame-Options", "SAMEORIGIN")
	if strings.HasPrefix(strings.ToLower(config.From(r).App.URL), "https://") {
		set("Strict-Transport-Security", "max-age=31536000")
	}

	return res
}

// ContentSecurityPolicy builds the policy for one page. Scripts must come
// from this origin and carry the page's nonce; Inertia's page data is a JSON
// <script> that browsers never run, so it needs nothing. Styles allow
// 'unsafe-inline' because MUI's Emotion inserts <style> rules at run time.
// dev is the Vite development server's origin while `npm run dev` runs, or
// "".
func ContentSecurityPolicy(nonce, dev string) string {
	scripts := []string{"'self'", "'nonce-" + nonce + "'"}
	styles := []string{"'self'", "'unsafe-inline'"}
	// The font is bundled by Vite and served from this site.
	fonts := []string{"'self'", "data:"}
	connect := []string{"'self'"}
	if dev != "" {
		scripts = append(scripts, dev)
		styles = append(styles, dev)
		fonts = append(fonts, dev)
		connect = append(connect, dev, websocket(dev))
	}

	directives := []string{
		"default-src 'self'",
		"script-src " + strings.Join(scripts, " "),
		"style-src " + strings.Join(styles, " "),
		"font-src " + strings.Join(fonts, " "),
		// blob: lets the order page preview a photo before it's uploaded.
		"img-src 'self' data: blob:",
		"connect-src " + strings.Join(connect, " "),
		// The staff app's service worker (/sw.js) and manifest are served
		// from this site.
		"worker-src 'self'",
		"manifest-src 'self'",
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'self'",
	}

	return strings.Join(directives, "; ")
}

// origin trims a URL such as http://localhost:5173/ to its origin.
func origin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}

	return u.Scheme + "://" + u.Host
}

func websocket(origin string) string {
	if rest, ok := strings.CutPrefix(origin, "https://"); ok {
		return "wss://" + rest
	}

	return "ws://" + strings.TrimPrefix(origin, "http://")
}

// Order placement limits, per IP address.
const (
	OrdersPerMinute = 10
	OrdersPerHour   = 60
)

// ThrottleOrders limits how many orders one IP address may place, signed in
// or not, so a script can't flood a shop's queue. Every attempt counts,
// including invalid ones. Over the limit, JSON clients get a 429 with
// Retry-After; the order page gets a message on its form instead, so the
// customer keeps what they filled in.
type ThrottleOrders struct{}

func (ThrottleOrders) Handle(r *web.Request, next web.Next) *web.Response {
	_, err := rate.Attempt(r, "orders:ip:"+r.IP(), rate.PerMinute(OrdersPerMinute), rate.PerHour(OrdersPerHour))
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok && !r.ExpectsJSON() {
		return web.Fail(tooMany.On("items", "Too many orders from this connection. Please wait :seconds seconds and try again."))
	}
	if err != nil {
		return web.Fail(err)
	}

	return next(r)
}
