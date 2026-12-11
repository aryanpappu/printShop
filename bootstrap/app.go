package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/notification"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/notifications"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/audit"
	"app/support/i18n"
	"app/support/security"
)

func Options() laravel.Options {
	// Read from the environment in Configure, which runs before Middleware.
	proxies := security.DefaultTrustedProxies

	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Bare:   routes.Bare,
			Health: "/up",
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			// TRUSTED_PROXIES: only the proxy in front of the app (nginx in
			// Docker, or a tunnel such as cloudflared on the same host, which
			// the loopback default covers). See security.TrustedProxies.
			proxies = security.TrustedProxies(env.String("TRUSTED_PROXIES", ""))

			// Sparrow SMS is a notification channel of Chhapo's own (see
			// notifications/sparrow.go); the framework's texter only knows
			// log and telnyx, so it keeps "log" and is never used for texts.
			if cfg.SMS.Sender == "sparrow" {
				cfg.SMS.Sender = "log"
			}
		},
		NotificationChannels: []notification.Channel{notifications.SparrowChannel},
		// Validation errors and error messages in the visitor's language
		// (English or Nepali, see support/i18n).
		Errors: web.Errors{Render: i18n.RenderErrors},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = proxies

			// Only the app's own pages may call the API from a browser.
			m.Replace(middleware.HandleCORS{AllowedOrigins: []string{security.Origin(cfg.App.URL)}})

			// CSP (with a per-request nonce), Referrer-Policy, Permissions-Policy
			// and HSTS on https. Outermost in the web group so the nonce is set
			// before Inertia renders the page, error pages included.
			m.Web.Prepend(security.Headers{})

			m.Web.Append(auth.Session[models.User]{})

			// Keeps each request's anonymised address for the audit log.
			m.Web.Append(audit.Middleware{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})

			// English or Nepali: reads ?lang= and the lang cookie, and
			// translates toasts (errors: see Errors above). Inside the
			// Inertia middleware, so a toast is translated before the
			// redirect keeps it. The lang cookie stays plain text so the
			// language menu (and browser tests) can set it.
			m.Replace(middleware.EncryptCookies{Except: []string{i18n.Cookie}})
			m.Web.Append(i18n.Middleware{})
			m.API.Append(i18n.Middleware{})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth":   nil,
	}

	// The page's language (see support/i18n); the root view puts it on
	// <html lang> too.
	props["locale"] = i18n.Resolve(r).Page

	if user := models.CurrentUser(r); user != nil {
		props["auth"] = map[string]any{
			"name": user.Name, "email": user.Email, "role": user.Role,
			"super_admin": user.SuperAdmin, "has_shop": user.ShopID != nil,
		}
		// A shop that signed up itself shows a "waiting for approval"
		// notice to its staff until a platform admin approves it.
		if status, err := shopStatus(r, user); err == nil && status != "" && status != models.ShopActive {
			props["shop_status"] = status
		}
	}

	return props, nil
}

// shopStatus reads the status of the signed-in user's shop, or "" when they
// have none.
func shopStatus(r *web.Request, user *models.User) (models.ShopStatus, error) {
	if user.ShopID == nil {
		return "", nil
	}

	return db.Table("shops").WhereEq("id", *user.ShopID).Value[models.ShopStatus](r, "status")
}
