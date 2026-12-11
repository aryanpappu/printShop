package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// DemoLogin is a public demo account the login page offers to sign in with.
type DemoLogin struct {
	Label    string `json:"label"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Staff/Login", inertia.Props{"demo_logins": demoLogins(r)})
}

// demoLogins lists the demo shop's logins in demo mode only. Their password
// is public on purpose: the demo resets every night and its logins can't
// change their email or password.
func demoLogins(r *web.Request) []DemoLogin {
	demo := services.From(r).Demo
	if !demo.Enabled {
		return nil
	}

	logins := []DemoLogin{}
	if demo.OwnerEmail != "" {
		logins = append(logins, DemoLogin{Label: "Shop owner", Email: demo.OwnerEmail, Password: demo.Password})
	}
	if demo.StaffEmail != "" {
		logins = append(logins, DemoLogin{Label: "Counter staff", Email: demo.StaffEmail, Password: demo.Password})
	}

	return logins
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	// Two limits, each counted atomically: a few tries per email from one
	// address, and a cap on all tries from one address, so guessing one
	// password across many emails (password spraying) is slow too.
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if err := throttleLogin(r, key); err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	if user := models.CurrentUser(r); user != nil && user.SuperAdmin && user.ShopID == nil {
		return auth.RedirectIntendedRoute("admin")
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// Login limits, per IP address.
const (
	LoginsPerEmailPerMinute = 5
	LoginsPerMinute         = 20
	LoginsPerHour           = 100
)

func throttleLogin(r *web.Request, key string) error {
	_, err := rate.Attempt(r, "login-ip:"+r.IP(), rate.PerMinute(LoginsPerMinute), rate.PerHour(LoginsPerHour))
	if err == nil {
		_, err = rate.Attempt(r, key, rate.PerMinute(LoginsPerEmailPerMinute))
	}
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return tooMany.On("email", "Too many login attempts. Please try again in a minute.")
	}

	return err
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
