package account

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/twofactor"
	"app/models"
	"app/services"
	"app/support/audit"
)

// DemoLoginLocked is the answer when someone tries to change a demo login's
// email or password, so the next visitor can still sign in with it.
const DemoLoginLocked = "This is a shared demo login, so its email and password can't be changed. The demo resets every night."

type UpdateAccount struct {
	Name            string `json:"name"`
	Email           string `json:"email" transform:"lowercase"`
	CurrentPassword string `json:"current_password"`
}

func (f *UpdateAccount) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255),
			rule.Unique("users", "email").IgnoreCase().Ignore(user.ID).Message("This email can't be used for this account. Please use another one.")),
		rule.Field(&f.CurrentPassword,
			rule.When(f.Email != user.Email, rule.Required.Message("Enter your current password to change your email."), auth.CurrentPassword)),
	), nil
}

// Edit shows the signed-in user's own account.
func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	var shop *models.Shop
	if user.ShopID != nil {
		found, err := model.Find[models.Shop](r, *user.ShopID)
		if err != nil {
			return web.Fail(err)
		}
		shop = &found
	}

	return inertia.Render("Staff/Account", inertia.Props{
		"user":       user,
		"shop":       shop,
		"two_factor": twofactor.StateOf(r, user),
	})
}

// Update changes the signed-in user's name and email address.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateAccount]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if form.Email != user.Email && services.From(r).Demo.IsDemoLogin(user.Email) {
		return web.Invalid("email", DemoLoginLocked)
	}
	previous := user.Email
	if err := model.Update(r, user, db.Values{"name": form.Name, "email": form.Email}); err != nil {
		return web.Fail(err)
	}
	if previous != form.Email {
		audit.Record(r, audit.Entry{
			Action: audit.AccountUpdated, SubjectType: "user", SubjectID: audit.ID(user.ID),
			Details: map[string]any{"email_from": previous, "email_to": form.Email},
		})
	}

	inertia.Flash(r, "toast", "Account details saved.")

	return web.RedirectRoute("account.edit")
}
