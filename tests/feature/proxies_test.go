package feature_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/support/security"
)

func ordersPath(t *testing.T, client *laraveltest.Client) string {
	t.Helper()

	return "/s/" + openShop(t, client).Slug + "/orders"
}

// exhaustOrderLimit uses up the order-placing limit for whoever client is.
func exhaustOrderLimit(client *laraveltest.Client, path string) {
	for range security.OrdersPerMinute {
		client.PostJSON(path, map[string]any{}).AssertUnprocessable()
	}
	client.PostJSON(path, map[string]any{}).AssertTooManyRequests()
}

// S2: a visitor who connects directly can't pick their own address with
// X-Forwarded-For to get a fresh rate limit, even from a private network
// such as the shop Wi-Fi.
func TestForwardedForIsIgnoredFromVisitors(t *testing.T) {
	for _, peer := range []string{"192.0.2.1", "192.168.1.5", "10.0.0.8", "172.20.0.3"} {
		t.Run(peer, func(t *testing.T) {
			client := newClient(t)
			path := ordersPath(t, client)
			visitor := client.WithIP(peer)

			for i := range security.OrdersPerMinute {
				visitor.WithHeader("X-Forwarded-For", "198.51.100."+strconv.Itoa(i+1)).
					PostJSON(path, map[string]any{}).AssertUnprocessable()
			}
			visitor.WithHeader("X-Forwarded-For", "203.0.113.99").
				PostJSON(path, map[string]any{}).AssertTooManyRequests()
		})
	}
}

// A proxy on the same machine (nginx, a tunnel) is trusted, so each visitor
// behind it gets their own limit, and a chain the visitor started can't
// change which address counts.
func TestALoopbackProxysForwardedAddressIsUsed(t *testing.T) {
	client := newClient(t)
	path := ordersPath(t, client)
	proxy := client.WithIP("127.0.0.1")

	exhaustOrderLimit(proxy.WithHeader("X-Forwarded-For", "203.0.113.50"), path)

	proxy.WithHeader("X-Forwarded-For", "203.0.113.51").PostJSON(path, map[string]any{}).AssertUnprocessable()
	proxy.WithHeader("X-Forwarded-For", "9.9.9.9, 203.0.113.50").PostJSON(path, map[string]any{}).AssertTooManyRequests()
}

func TestTrustedProxiesComeFromTheEnvironment(t *testing.T) {
	client := newClientWith(t, laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "10.20.0.0/16, 127.0.0.1"}))
	path := ordersPath(t, client)

	exhaustOrderLimit(client.WithIP("10.20.3.4").WithHeader("X-Forwarded-For", "203.0.113.60"), path)
	client.WithIP("10.20.3.4").WithHeader("X-Forwarded-For", "203.0.113.61").PostJSON(path, map[string]any{}).AssertUnprocessable()

	// Outside the list, the header is ignored again.
	other := client.WithIP("10.21.0.1")
	exhaustOrderLimit(other.WithHeader("X-Forwarded-For", "203.0.113.62"), path)
	other.WithHeader("X-Forwarded-For", "203.0.113.63").PostJSON(path, map[string]any{}).AssertTooManyRequests()
}

func TestTrustedProxiesAreReadSafely(t *testing.T) {
	cases := map[string][]string{
		"":                           security.DefaultTrustedProxies,
		"  ":                         security.DefaultTrustedProxies,
		"172.31.253.0/28":            {"172.31.253.0/28"},
		" 127.0.0.0/8 , ::1/128 ,, ": {"127.0.0.0/8", "::1/128"},
	}
	for value, want := range cases {
		got := security.TrustedProxies(value)
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Errorf("TrustedProxies(%q) = %v, want %v", value, got, want)
		}
	}
}

// S9: behind a TLS proxy, cookies get the Secure flag because the trusted
// proxy says the visitor used https. A visitor saying so has no effect.
func TestCookiesAreSecureBehindAnHTTPSProxy(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	login := url.Values{"email": {user.Email}, "password": {"password"}}

	res := client.WithIP("127.0.0.1").WithHeader("X-Forwarded-Proto", "https").WithoutRedirects().
		Post("/login", login).AssertRedirectToRoute("dashboard")
	assertCookiesSecure(t, res.Header.Values("Set-Cookie"), true)

	res = client.WithIP("192.0.2.9").WithHeader("X-Forwarded-Proto", "https").WithoutRedirects().
		Post("/login", login).AssertRedirectToRoute("dashboard")
	assertCookiesSecure(t, res.Header.Values("Set-Cookie"), false)
}

func assertCookiesSecure(t *testing.T, cookies []string, want bool) {
	t.Helper()

	if len(cookies) == 0 {
		t.Fatal("the response set no cookies")
	}
	for _, cookie := range cookies {
		secure := strings.Contains(strings.ToLower(cookie), "; secure")
		if secure != want {
			t.Errorf("cookie %q: Secure = %v, want %v", strings.SplitN(cookie, "=", 2)[0], secure, want)
		}
	}
}

// S16: only a trusted proxy may name the host, and even then only hosts the
// app answers for.
func TestForwardedHostIsIgnoredFromVisitors(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	res := client.WithIP("192.0.2.10").WithHeader("X-Forwarded-Host", "evil.example").
		ActingAs(&owner).Get("/staff/settings").AssertOK()
	link := res.Prop[string]("order_url")
	if !strings.HasSuffix(link, "/s/"+shop.Slug) || strings.Contains(link, "evil.example") {
		t.Errorf("the QR link is %q", link)
	}
}

// S6: the API answers cross-origin requests only from the app's own origin.
func TestTheAPIOnlyAllowsTheAppsOwnOrigin(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	own := security.Origin(config.From(client.Context()).App.URL)

	preflight := func(origin string) string {
		request := httptest.NewRequest(http.MethodOptions, "/api/shops/"+shop.Slug+"/uploads", nil)
		request.Header.Set("Origin", origin)
		request.Header.Set("Access-Control-Request-Method", "POST")

		return client.Do(request).Header.Get("Access-Control-Allow-Origin")
	}

	if got := preflight("https://evil.example"); got != "" {
		t.Errorf("another site was allowed: Access-Control-Allow-Origin = %q", got)
	}
	if got := preflight(own); got != own {
		t.Errorf("the app's own origin %q got Access-Control-Allow-Origin = %q", own, got)
	}
}

// S15: the starter's example endpoints are gone.
func TestTheStarterEndpointsAreGone(t *testing.T) {
	client := newClient(t)

	client.Get("/api/version").AssertNotFound()
}

// T6: signing out ends the session.
func TestStaffCanSignOut(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.WithoutRedirects().
		Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertAuthenticatedAs(&user)
	client.WithoutRedirects().Post("/staff/logout", nil).AssertRedirect("/").AssertGuest()
	client.WithoutRedirects().Get("/staff").AssertRedirect("/login")
}
