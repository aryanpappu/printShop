package memberpasswords

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/team"
	"app/services"
	"app/support/audit"
)

type ResetPassword struct {
	Password string `json:"password"`
}

func (f *ResetPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

// Update sets a new password for a team member who can't log in. Changing the
// hash also signs them out everywhere else.
func Update(r *web.Request) *web.Response {
	member, err := team.FindMember(r)
	if err != nil {
		return web.Fail(err)
	}
	if services.From(r).Demo.IsDemoLogin(member.Email) {
		return web.Invalid("password", account.DemoLoginLocked)
	}

	form, err := r.Validate[ResetPassword]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &member, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action: audit.TeamPasswordReset, SubjectType: "user", SubjectID: audit.ID(member.ID),
		Details: map[string]any{"name": member.Name},
	})
	inertia.Flash(r, "toast", "Password changed for "+member.Name+".")

	return web.RedirectRoute("team.index")
}
