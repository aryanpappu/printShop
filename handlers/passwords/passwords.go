package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/models"
	"app/services"
	"app/support/audit"
)

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

// Update changes the signed-in user's own password. This device stays signed
// in; every other session and remember cookie stops working.
func Update(r *web.Request) *web.Response {
	if services.From(r).Demo.IsDemoLogin(models.CurrentUser(r).Email) {
		return web.Invalid("password", account.DemoLoginLocked)
	}

	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	audit.Record(r, audit.Entry{Action: audit.PasswordChanged, SubjectType: "user", SubjectID: audit.ID(user.ID)})

	inertia.Flash(r, "toast", "Password changed.")

	return web.RedirectRoute("account.edit")
}
