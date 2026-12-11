package security

import (
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/web"
)

// DefaultTrustedProxies trusts only a reverse proxy or tunnel on the same
// host (such as cloudflared, or nginx with the app on 127.0.0.1).
var DefaultTrustedProxies = []string{"127.0.0.0/8", "::1/128"}

// TrustedProxies reads TRUSTED_PROXIES, a comma-separated list of addresses
// or networks whose X-Forwarded-* headers the app believes. Trust only the
// proxy that talks to the app: any other address listed here could claim to
// be any visitor and escape the rate limits.
func TrustedProxies(value string) []string {
	proxies := []string{}
	for entry := range strings.SplitSeq(value, ",") {
		if entry = strings.TrimSpace(entry); entry != "" {
			proxies = append(proxies, entry)
		}
	}
	if len(proxies) == 0 {
		return DefaultTrustedProxies
	}

	return proxies
}

// Origin trims a URL such as https://print.example.com/path to its origin,
// or returns "" when it has none.
func Origin(raw string) string {
	return origin(raw)
}

// SameOrigin refuses requests that a browser sent from another site. The
// upload API has no session or CSRF token (customers have no account), so
// without this any web page could make its visitors' browsers fill a shop's
// disk. Browsers send Origin (and Sec-Fetch-Site) on every cross-origin
// POST; other clients, such as curl, are left to the rate limits.
type SameOrigin struct{}

func (SameOrigin) Handle(r *web.Request, next web.Next) *web.Response {
	if strings.EqualFold(r.Header.Get("Sec-Fetch-Site"), "cross-site") {
		return web.Abortf(http.StatusForbidden, "Uploads must come from this site.")
	}

	if from := r.Header.Get("Origin"); from != "" {
		u, err := url.Parse(from)
		if err != nil || u.Host == "" || !strings.EqualFold(u.Host, r.Host) {
			return web.Abortf(http.StatusForbidden, "Uploads must come from this site.")
		}
	}

	return next(r)
}
