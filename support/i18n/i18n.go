// Package i18n chooses the language of each request (English or Nepali) and
// translates the messages the server sends people: validation errors, flash
// toasts, error pages and the "ready" SMS.
//
// The language is chosen in this order:
//
//  1. a ?lang=en or ?lang=ne query on any page, which also sets the lang
//     cookie for later visits;
//  2. the lang cookie (plain text, so the browser's language menu and
//     browser tests can set it);
//  3. the area's default: Nepali on customer pages (home, /s/{shop},
//     /orders/*, /payments/*, /signup) and English on staff and admin pages.
//
// Messages follow the same choice, with one difference: a request with no
// cookie that doesn't render a page itself (a form post, an API call) uses
// the X-Locale header the app's own pages send with every request, and
// English without it. So a browser always gets messages in the language its
// page shows, while a client that names no language (an API caller, a Go
// test) keeps getting English.
//
// Translations live in a catalogue keyed by the English text (see
// nepali.go), so handlers keep writing plain English messages and the
// English tests keep passing.
package i18n

import (
	"context"
	"encoding/json/v2"
	"errors"
	"maps"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/web"
)

// Locale is a language the app speaks.
type Locale string

const (
	English Locale = "en"
	Nepali  Locale = "ne"
)

const (
	// Cookie is the cookie that remembers the visitor's language.
	Cookie = "lang"
	// Query is the query parameter that switches the language on any page.
	Query = "lang"
	// Header is the header the app's pages send with every request, naming
	// the language the page shows.
	Header = "X-Locale"
)

// cookieLifetime is how long the browser keeps the language choice.
const cookieLifetime = 400 * 24 * time.Hour

// Parse returns the locale named by value ("en" or "ne", in any case).
func Parse(value string) (Locale, bool) {
	switch Locale(strings.ToLower(strings.TrimSpace(value))) {
	case English:
		return English, true
	case Nepali:
		return Nepali, true
	}

	return "", false
}

// customerPrefixes are the paths customers use. Their pages default to
// Nepali; everything else (staff, admin, sign-in) defaults to English.
var customerPrefixes = []string{"/s/", "/orders/", "/payments/"}

// CustomerPath reports whether path is a customer page.
func CustomerPath(path string) bool {
	if path == "/" || path == "" || path == "/signup" || path == "/offline" {
		return true
	}
	for _, prefix := range customerPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}

// Default returns the language of a page at path when the visitor hasn't
// chosen one.
func Default(path string) Locale {
	if CustomerPath(path) {
		return Nepali
	}

	return English
}

// Choice is the language of one request.
type Choice struct {
	// Page is the language the page renders in.
	Page Locale
	// Messages is the language of messages sent in answer to a form post or
	// an API call (see the package doc).
	Messages Locale
	// Chosen is set when the request carried ?lang=, so the cookie is set.
	Chosen bool
}

type choiceKey struct{}

// Resolve works out the language of r from its query, cookie, header and
// path.
func Resolve(r *web.Request) Choice {
	if locale, ok := Parse(r.URL.Query().Get(Query)); ok {
		return Choice{Page: locale, Messages: locale, Chosen: true}
	}
	if locale, ok := Parse(r.CookieValue(Cookie)); ok {
		return Choice{Page: locale, Messages: locale}
	}

	choice := Choice{Page: Default(r.URL.Path), Messages: English}
	if locale, ok := Parse(r.Header.Get(Header)); ok {
		choice.Messages = locale
	}

	return choice
}

// From returns the language choice of the request ctx belongs to, or
// English when the request didn't pass through [Middleware].
func From(ctx context.Context) Choice {
	if choice, ok := ctx.Value(choiceKey{}).(Choice); ok {
		return choice
	}

	return Choice{Page: English, Messages: English}
}

// PageLocale is the language the page for ctx renders in.
func PageLocale(ctx context.Context) Locale {
	return From(ctx).Page
}

// MessageLocale is the language of messages sent from ctx's request, such
// as the language an order is placed in.
func MessageLocale(ctx context.Context) Locale {
	return From(ctx).Messages
}

// T translates an English message into the language of ctx's messages.
func T(ctx context.Context, english string) string {
	return Translate(MessageLocale(ctx), english)
}

// Middleware picks the request's language, sets the lang cookie when the
// visitor chose one with ?lang=, and translates the flash toasts of the
// response. Errors are translated by [RenderErrors] as they are rendered.
//
// It runs in the web group (inside the Inertia middleware, so a toast is
// translated before the redirect keeps it) and in the API group.
type Middleware struct{}

func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	choice := Resolve(r)
	r = r.WithContext(context.WithValue(r.Context(), choiceKey{}, choice))
	before := flashed(r)

	res := next(r)

	if locale := answerLocale(r, choice); locale != English {
		translateFlash(r, before, locale)
	}
	if choice.Chosen {
		res.WithCookie(cookie(choice.Page))
	}

	return res
}

// answerLocale is the language of the messages in the answer to r.
func answerLocale(r *web.Request, choice Choice) Locale {
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && !r.ExpectsJSON() {
		// A page answers this request, so its messages match the page.
		return choice.Page
	}

	return choice.Messages
}

// RenderErrors translates the validation errors and the visitor-facing
// message of err in place, before the framework renders them as a JSON
// error, a redirect back with errors, or an error page. It renders nothing
// itself, so the default rendering applies. Set it as the application's
// web.Errors Render hook.
func RenderErrors(r *web.Request, err error) *web.Response {
	choice, ok := r.Context().Value(choiceKey{}).(Choice)
	if !ok {
		choice = Resolve(r)
	}
	if locale := answerLocale(r, choice); locale != English {
		translateError(err, locale)
	}

	return nil
}

// cookie remembers locale. It isn't HttpOnly, because the language menu
// switches it in the browser before reloading the page.
func cookie(locale Locale) *http.Cookie {
	return &http.Cookie{
		Name:     Cookie,
		Value:    string(locale),
		Path:     "/",
		MaxAge:   int(cookieLifetime / time.Second),
		SameSite: http.SameSiteLaxMode,
	}
}

// translateError translates the validation errors and the visitor-facing
// message of err in place.
func translateError(err error, locale Locale) {
	if input, ok := errors.AsType[*web.InputError](err); ok {
		for i := range input.Fields {
			for j, message := range input.Fields[i].Messages {
				input.Fields[i].Messages[j] = Translate(locale, message)
			}
		}
	}
	if failure, ok := errors.AsType[*web.Error](err); ok && failure.Message != "" {
		failure.Message = Translate(locale, failure.Message)
	}
}

// flashKey is where inertia.Flash keeps a request's flashed values: a map of
// key to the value's JSON.
const flashKey = "inertia.flash_data"

// flashed returns a copy of the values flashed so far, or nil without a
// session.
func flashed(r *web.Request) map[string]string {
	if !r.HasSession() {
		return nil
	}
	values, _ := r.Session().Value[map[string]string](flashKey)

	return maps.Clone(values)
}

// translateFlash translates the string values the handler flashed (those
// that differ from before), such as a "toast", so the next page shows them
// in the visitor's language. Codes the page translates itself (such as
// payment="paid") aren't in the catalogue and stay as they are.
func translateFlash(r *web.Request, before map[string]string, locale Locale) {
	after := flashed(r)
	changed := false
	for key, encoded := range after {
		if previous, ok := before[key]; ok && previous == encoded {
			continue
		}
		var text string
		if err := json.Unmarshal([]byte(encoded), &text); err != nil {
			continue
		}
		translated := Translate(locale, text)
		if translated == text {
			continue
		}
		value, err := json.Marshal(translated)
		if err != nil {
			continue
		}
		after[key] = string(value)
		changed = true
	}
	if changed {
		r.Session().Flash(flashKey, after)
	}
}
