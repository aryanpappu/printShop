// Package twofactor lets a user turn two-factor login on and off from their
// account page, and lets a platform admin turn it off for someone who lost
// their phone and their recovery codes.
package twofactor

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/audit"
)

// RecoveryCodesKey is the flash key that carries new recovery codes to the
// account page, which shows them once.
const RecoveryCodesKey = "recovery_codes"

// DemoLocked is the answer when a shared demo login tries to turn it on.
const DemoLocked = "This is a shared demo login, so two-factor login can't be turned on for it."

// State is what the account page shows about two-factor login.
type State struct {
	Enabled       bool     `json:"enabled"`
	Pending       *Pending `json:"pending"`
	RecoveryCodes []string `json:"recovery_codes"` // empty except right after they are made
	CodesLeft     int      `json:"codes_left"`
	DemoLocked    bool     `json:"demo_locked"`
}

// Pending is a secret waiting for its first code. The secret is shown so it
// can be typed into an app that can't scan the QR code.
type Pending struct {
	Secret string `json:"secret"`
	URI    string `json:"uri"`
}

// StateOf builds the account page's two-factor section for the signed-in
// user.
func StateOf(r *web.Request, user *models.User) State {
	// The signed-in user may have been loaded before a change this
	// request can't see, so read the two-factor columns afresh.
	if fresh, err := model.Find[models.User](r, user.ID); err == nil {
		user = &fresh
	}
	state := State{
		Enabled:    actions.TwoFactorEnabled(user),
		CodesLeft:  actions.RecoveryCodesLeft(user),
		DemoLocked: services.From(r).Demo.IsDemoLogin(user.Email),
	}
	if !state.Enabled && user.TwoFactorSecret != nil && user.TwoFactorSecret.Value != "" {
		state.Pending = &Pending{
			Secret: user.TwoFactorSecret.Value,
			URI:    actions.TwoFactorURI(config.From(r).App.Name, user),
		}
	}
	if codes, ok := r.Session().Value[[]string](RecoveryCodesKey); ok && len(codes) > 0 {
		state.RecoveryCodes = codes
	}

	return state
}

type Confirm struct {
	Code string `json:"code"`
}

func (f *Confirm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(12)))
}

type PasswordCheck struct {
	CurrentPassword string `json:"current_password"`
}

func (f *PasswordCheck) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword).Label("current password"))
}

// Store starts setting up two-factor login: a new secret for the user's
// authenticator app, shown as a QR code on the account page. It asks for the
// password, so someone at an unlocked computer can't add their own phone.
func Store(r *web.Request) *web.Response {
	user, err := currentUser(r)
	if err != nil {
		return web.Fail(err)
	}
	if services.From(r).Demo.IsDemoLogin(user.Email) {
		return web.Invalid("two_factor", DemoLocked)
	}
	if actions.TwoFactorEnabled(user) {
		return web.Invalid("two_factor", "Two-factor login is already on.")
	}
	if _, err := r.Validate[PasswordCheck](); err != nil {
		return web.Fail(err)
	}

	if _, err := actions.StartTwoFactor(r, user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("account.edit")
}

// Update confirms the setup with a code from the app and turns two-factor
// login on.
func Update(r *web.Request) *web.Response {
	user, err := currentUser(r)
	if err != nil {
		return web.Fail(err)
	}
	if services.From(r).Demo.IsDemoLogin(user.Email) {
		return web.Invalid("two_factor", DemoLocked)
	}

	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}

	codes, err := actions.ConfirmTwoFactor(r, user, form.Code)
	if errors.Is(err, actions.ErrTwoFactorCode) {
		return web.Invalid("code", "That code didn't match. Check the time on your phone and type the newest code from the app.")
	}
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{Action: audit.TwoFactorEnabled, SubjectType: "user", SubjectID: audit.ID(user.ID)})

	r.Session().Flash(RecoveryCodesKey, codes)
	inertia.Flash(r, "toast", "Two-factor login is on.")

	return web.RedirectRoute("account.edit")
}

// Destroy turns two-factor login off, or cancels a setup that was never
// confirmed. It needs the current password.
func Destroy(r *web.Request) *web.Response {
	user, err := currentUser(r)
	if err != nil {
		return web.Fail(err)
	}

	if _, err := r.Validate[PasswordCheck](); err != nil {
		return web.Fail(err)
	}

	wasOn := actions.TwoFactorEnabled(user)
	if err := actions.DisableTwoFactor(r, user); err != nil {
		return web.Fail(err)
	}

	if wasOn {
		audit.Record(r, audit.Entry{Action: audit.TwoFactorDisabled, SubjectType: "user", SubjectID: audit.ID(user.ID)})
		inertia.Flash(r, "toast", "Two-factor login is off.")
	}

	return web.RedirectRoute("account.edit")
}

// RecoveryCodes replaces the user's recovery codes, for when they've used
// some or lost the list. The old codes stop working.
func RecoveryCodes(r *web.Request) *web.Response {
	user, err := currentUser(r)
	if err != nil {
		return web.Fail(err)
	}
	if !actions.TwoFactorEnabled(user) {
		return web.Invalid("two_factor", "Turn on two-factor login first.")
	}
	if _, err := r.Validate[PasswordCheck](); err != nil {
		return web.Fail(err)
	}

	codes, err := actions.RegenerateRecoveryCodes(r, user)
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{Action: audit.TwoFactorCodes, SubjectType: "user", SubjectID: audit.ID(user.ID)})

	r.Session().Flash(RecoveryCodesKey, codes)
	inertia.Flash(r, "toast", "New recovery codes made. The old ones no longer work.")

	return web.RedirectRoute("account.edit")
}

type AdminReset struct {
	Email string `json:"email" transform:"lowercase"`
}

func (AdminReset) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.AdministerPlatform())
}

func (f *AdminReset) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

// Reset lets a platform admin turn off someone's two-factor login after
// checking who they are, such as when they lost their phone and their
// recovery codes. It's recorded in the activity log of the person's shop.
func Reset(r *web.Request) *web.Response {
	form, err := r.Validate[AdminReset]()
	if err != nil {
		return web.Fail(err)
	}

	member, err := model.Query[models.User]().WhereEq("email", strings.TrimSpace(form.Email)).First(r)
	if err != nil || !actions.TwoFactorEnabled(&member) {
		return web.Invalid("email", "No account with this email has two-factor login on.")
	}

	if err := actions.DisableTwoFactor(r, &member); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action:      audit.TwoFactorReset,
		ShopID:      member.ShopID,
		SubjectType: "user",
		SubjectID:   audit.ID(member.ID),
		Details:     map[string]any{"email": member.Email},
	})

	inertia.Flash(r, "toast", "Two-factor login is off for "+member.Email+".")

	return web.Back()
}

// currentUser reads the signed-in user afresh, with their two-factor
// columns as they are now.
func currentUser(r *web.Request) (*models.User, error) {
	user, err := model.Find[models.User](r, models.CurrentUser(r).ID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
