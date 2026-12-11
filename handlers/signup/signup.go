// Package signup lets a print shop open an account on its own at /signup,
// when the platform allows it (SIGNUP_ENABLED). A new shop starts pending:
// its owner can sign in and set up prices, services and the team, but
// customers can't order and the shop isn't listed until a platform admin
// approves it at /admin. There is no fee or trial yet.
package signup

import (
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/audit"
)

// ReservedSlugs can't be taken by a shop, so no shop can pass itself off as
// the platform or the demo.
var ReservedSlugs = []string{"admin", "api", "chhapo", "demo", "help", "login", "signup", "staff", "support", "www"}

type SignUp struct {
	ShopName  string `json:"shop_name"`
	Slug      string `json:"slug" transform:"lowercase"`
	Address   string `json:"address"`
	Phone     string `json:"phone"`
	OwnerName string `json:"owner_name"`
	Email     string `json:"email" transform:"lowercase"`
	Password  string `json:"password"`
	Terms     bool   `json:"terms"`
	// Website is a honeypot: the field is hidden from people, so only a bot
	// fills it in.
	Website string `json:"website"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShopName, rule.Required, rule.Max(100)).Label("shop name"),
		rule.Field(&f.Slug, rule.Required, rule.Min(3), rule.Max(60),
			rule.Regex(`^[a-z0-9]+(-[a-z0-9]+)*$`).Message("The web address may only use lowercase letters, numbers and single dashes."),
			rule.Unique("shops", "slug").Message("Another shop already uses this web address.")).Label("web address"),
		rule.Field(&f.Address, rule.Required, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Max(20), rule.Regex(`^[0-9+\- ]*$`)),
		rule.Field(&f.OwnerName, rule.Required, rule.Max(100)).Label("your name"),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255),
			rule.Unique("users", "email").IgnoreCase().Message("Someone already has an account with this email. Log in instead.")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
		rule.Field(&f.Terms, rule.Accepted.Message("Please agree to use Chhapo fairly.")).Label("terms"),
		rule.Field(&f.Website, rule.Max(255)),
	)
}

// Create shows the sign-up form.
func Create(r *web.Request) *web.Response {
	if !services.From(r).SignupEnabled {
		return web.Abort(http.StatusNotFound)
	}

	return inertia.Render("Signup", inertia.Props{})
}

// Store opens the shop, pending approval, with its owner's account, and
// signs the owner in so they can set it up.
func Store(r *web.Request) *web.Response {
	if !services.From(r).SignupEnabled {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	// A bot that filled the hidden field gets the same answer a person
	// would, and nothing is created.
	if strings.TrimSpace(form.Website) != "" {
		inertia.Flash(r, "status", "Thanks! We'll be in touch once your shop is approved.")

		return web.RedirectRoute("login")
	}

	if slices.Contains(ReservedSlugs, form.Slug) {
		return web.Invalid("slug", "This web address is reserved. Please choose another.")
	}

	shop := models.Shop{
		Slug:            form.Slug,
		Name:            form.ShopName,
		Address:         form.Address,
		Phone:           form.Phone,
		AcceptingOrders: new(false),
		Status:          models.ShopPending,
	}
	owner, err := actions.OpenShopWithOwner(r, &shop, actions.NewAccount{
		Name:     form.OwnerName,
		Email:    form.Email,
		Password: form.Password,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &owner, false); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action: audit.ShopSignedUp, ShopID: new(shop.ID), UserID: new(owner.ID), SubjectType: "shop", SubjectID: audit.ID(shop.ID),
		Details: map[string]any{"name": shop.Name, "slug": shop.Slug},
	})

	inertia.Flash(r, "toast", "Welcome to Chhapo! Set your prices while we check your shop.")

	return web.RedirectRoute("settings.edit")
}
