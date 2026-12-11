package account

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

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
			rule.Unique("users", "email").IgnoreCase().Ignore(user.ID).Message("Someone already has an account with this email.")),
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
		"user": user,
		"shop": shop,
	})
}

// Update changes the signed-in user's name and email address.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateAccount]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := model.Update(r, user, db.Values{"name": form.Name, "email": form.Email}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Account details saved.")

	return web.RedirectRoute("account.edit")
}
