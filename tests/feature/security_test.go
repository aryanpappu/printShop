package feature_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/support/security"
)

var cspNonce = regexp.MustCompile(`'nonce-([^']+)'`)

func TestPagesSendSecurityHeaders(t *testing.T) {
	client := newClient(t)

	res := client.Get("/").
		AssertOK().
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("X-Frame-Options", "SAMEORIGIN").
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertHeader("Permissions-Policy", security.PermissionsPolicy).
		AssertHeaderContains("Content-Security-Policy", "default-src 'self'").
		AssertHeaderContains("Content-Security-Policy", "frame-ancestors 'self'").
		AssertHeaderContains("Content-Security-Policy", "object-src 'none'").
		AssertHeaderContains("Content-Security-Policy", "style-src 'self' 'unsafe-inline';").
		// The font is served from this site, never a third-party CDN.
		AssertHeaderContains("Content-Security-Policy", "font-src 'self' data:;").
		AssertHeaderMissing("Strict-Transport-Security")

	// The page's own script tags carry the nonce the policy allows.
	match := cspNonce.FindStringSubmatch(res.Header.Get("Content-Security-Policy"))
	if match == nil {
		t.Fatalf("the policy has no script nonce: %s", res.Header.Get("Content-Security-Policy"))
	}
	if !strings.Contains(res.Body, `nonce="`+match[1]+`"`) {
		t.Errorf("the page's scripts don't carry the policy's nonce %q", match[1])
	}
	if strings.Contains(res.Body, "<script>") {
		t.Error("the page has an inline script without a nonce")
	}

	// Each request gets a fresh nonce.
	again := cspNonce.FindStringSubmatch(client.Get("/").Header.Get("Content-Security-Policy"))
	if again == nil || again[1] == match[1] {
		t.Error("the nonce was reused across requests")
	}
}

func TestTheOrderPageAndErrorPagesSendThePolicyToo(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	client.Get("/s/"+shop.Slug).
		AssertOK().
		AssertInertia("Orders/Create").
		AssertHeaderContains("Content-Security-Policy", "img-src 'self' data: blob:")

	client.Get("/no-such-page").
		AssertNotFound().
		AssertHeaderPresent("Content-Security-Policy").
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin")
}

func TestHSTSIsSentOnlyWhenTheAppIsServedOverHTTPS(t *testing.T) {
	client := newClientWith(t, laraveltest.Env(map[string]string{"APP_URL": "https://chhapo.example"}))

	client.Get("/").AssertOK().AssertHeader("Strict-Transport-Security", "max-age=31536000")
}

func TestPlacingOrdersIsRateLimitedPerIP(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	path := "/s/" + shop.Slug + "/orders"

	for range security.OrdersPerMinute {
		// Invalid orders count too: the limit is on attempts.
		client.PostJSON(path, map[string]any{}).AssertUnprocessable()
	}

	client.PostJSON(path, map[string]any{}).
		AssertTooManyRequests().
		AssertHeaderPresent("Retry-After")

	// Another customer, on another connection, isn't affected.
	client.WithIP("203.0.113.7").PostJSON(path, map[string]any{}).AssertUnprocessable()
}

func TestTheOrderFormShowsTheRateLimitAsAFormError(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	page := "/s/" + shop.Slug

	for range security.OrdersPerMinute {
		client.WithoutRedirects().From(page).Post(page+"/orders", url.Values{}).AssertRedirectBackWithErrors("customer_name")
	}

	// The customer goes back to the form, with what they typed, and a message.
	client.WithoutRedirects().From(page).Post(page+"/orders", url.Values{}).AssertRedirectBackWithErrors("items")
}

func TestAFileThatOnlyLooksLikeAnImageIsRejected(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)

	png := append([]byte("\x89PNG\r\n\x1a\n"), []byte("definitely not image data, just text pretending to be a png")...)

	client.WithHeader("Accept", "application/json").
		Upload("/api/shops/"+shop.Slug+"/uploads", nil, webtest.File{Field: "file", Name: "photo.png", Content: png}).
		AssertUnprocessable().
		AssertInvalid("file")

	client.AssertDatabaseEmpty("uploads")
}

func TestTheReadinessCheckPingsTheDatabase(t *testing.T) {
	client := newClient(t)

	client.Get("/ready").
		AssertOK().
		AssertJSONPath("status", "ok").
		AssertJSONPath("database", "up").
		AssertHeaderMissing("Set-Cookie")
}
