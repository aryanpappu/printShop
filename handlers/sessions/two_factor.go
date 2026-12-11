package sessions

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/audit"
)

// FailedMessage is the answer to a wrong email or password, the same for
// both so it doesn't tell which accounts exist.
const FailedMessage = "These credentials do not match our records."

// challengeKey holds a sign-in that passed the password and waits for the
// two-factor code. The user isn't signed in until the code is right.
const challengeKey = "login.two_factor"

// Limits on the code page.
const (
	// ChallengeLifetime is how long the code page waits after the password.
	ChallengeLifetime = 5 * time.Minute
	// ChallengeTries is how many wrong codes one password sign-in allows
	// before starting over.
	ChallengeTries = 5
	// CodesPerMinute caps tries per account across every device, and
	// CodesPerMinutePerIP all tries from one address.
	CodesPerMinute      = 5
	CodesPerMinutePerIP = 20
)

type challenge struct {
	UserID    int64     `json:"user_id"`
	Remember  bool      `json:"remember"`
	ExpiresAt time.Time `json:"expires_at"`
	Tries     int       `json:"tries"`
}

type TwoFactorLogin struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func (f *TwoFactorLogin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Max(12)),
		rule.Field(&f.RecoveryCode, rule.Max(32)).Label("recovery code"),
	)
}

func startChallenge(r *web.Request, user *models.User, remember bool) {
	// A new session ID, as signing in would give, so one an attacker
	// planted before the password step can't ride along.
	r.Session().Regenerate()
	r.Session().Put(challengeKey, challenge{
		UserID:    user.ID,
		Remember:  remember,
		ExpiresAt: date.Now(r).Add(ChallengeLifetime),
	})
}

func pendingChallenge(r *web.Request) (challenge, bool) {
	c, ok := r.Session().Value[challenge](challengeKey)
	if !ok || c.UserID == 0 || date.Now(r).After(c.ExpiresAt) {
		r.Session().Forget(challengeKey)

		return challenge{}, false
	}

	return c, true
}

// TwoFactor shows the code page after a correct password.
func TwoFactor(r *web.Request) *web.Response {
	if _, ok := pendingChallenge(r); !ok {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Staff/TwoFactorChallenge", inertia.Props{})
}

// VerifyTwoFactor finishes signing in with a code from the user's app or one
// of their recovery codes.
func VerifyTwoFactor(r *web.Request) *web.Response {
	c, ok := pendingChallenge(r)
	if !ok {
		inertia.Flash(r, "status", "That took too long. Please sign in again.")

		return web.RedirectRoute("login")
	}

	form, err := r.Validate[TwoFactorLogin]()
	if err != nil {
		return web.Fail(err)
	}
	code, recovery := strings.TrimSpace(form.Code), strings.TrimSpace(form.RecoveryCode)
	field := "code"
	if code == "" {
		field = "recovery_code"
	}
	if code == "" && recovery == "" {
		return web.Invalid("code", "Type the 6-digit code from your authenticator app.")
	}

	if err := throttleCodes(r, c.UserID, field); err != nil {
		return web.Fail(err)
	}

	user, err := model.Find[models.User](r, c.UserID)
	if err != nil {
		r.Session().Forget(challengeKey)

		return web.RedirectRoute("login")
	}

	usedRecovery := false
	codesLeft := 0
	if code != "" {
		err = actions.VerifyTwoFactorCode(r, &user, code)
	} else {
		codesLeft, err = actions.UseRecoveryCode(r, user.ID, recovery)
		usedRecovery = err == nil
	}
	if errors.Is(err, actions.ErrTwoFactorCode) {
		return wrongCode(r, c, &user, field)
	}
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Forget(challengeKey)
	if err := auth.Login(r, &user, c.Remember); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{Action: audit.LoginSucceeded, Details: map[string]any{"two_factor": true}})
	if usedRecovery {
		audit.Record(r, audit.Entry{
			Action: audit.TwoFactorRecovery, SubjectType: "user", SubjectID: audit.ID(user.ID),
			Details: map[string]any{"codes_left": codesLeft},
		})
		inertia.Flash(r, "toast", "Signed in with a recovery code. You have "+strconv.Itoa(codesLeft)+" left; make new ones on your account page.")
	}

	return home(&user)
}

// wrongCode counts a wrong code against this sign-in and records it. After
// ChallengeTries wrong codes the password has to be typed again.
func wrongCode(r *web.Request, c challenge, user *models.User, field string) *web.Response {
	audit.Record(r, audit.Entry{Action: audit.TwoFactorFailed, UserID: new(user.ID), ShopID: user.ShopID})

	c.Tries++
	if c.Tries >= ChallengeTries {
		r.Session().Forget(challengeKey)
		inertia.Flash(r, "status", "Too many wrong codes. Please sign in again.")

		return web.RedirectRoute("login")
	}
	r.Session().Put(challengeKey, c)

	if field == "recovery_code" {
		return web.Invalid(field, "That recovery code didn't match, or it was already used.")
	}

	return web.Invalid(field, "That code didn't match. Type the newest code from your authenticator app.")
}

func throttleCodes(r *web.Request, userID int64, field string) error {
	_, err := rate.Attempt(r, "two-factor-ip:"+r.IP(), rate.PerMinute(CodesPerMinutePerIP))
	if err == nil {
		_, err = rate.Attempt(r, "two-factor:"+strconv.FormatInt(userID, 10), rate.PerMinute(CodesPerMinute))
	}
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return tooMany.On(field, "Too many tries. Please wait a minute and try again.")
	}

	return err
}

// loginFailed records a wrong email or password in the activity log of the
// account's shop, when the email belongs to an account.
func loginFailed(r *web.Request, email string) {
	entry := audit.Entry{Action: audit.LoginFailed, Details: map[string]any{"email": strings.ToLower(strings.TrimSpace(email))}}

	user, err := model.Query[models.User]().WhereEq("email", strings.ToLower(strings.TrimSpace(email))).First(r)
	if err == nil {
		entry.UserID = new(user.ID)
		entry.ShopID = user.ShopID
	}

	audit.Record(r, entry)
}
