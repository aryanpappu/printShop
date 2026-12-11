package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/support/totp"
)

var twoFactorNow = time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC)

func codeAt(t *testing.T, secret string, at time.Time) string {
	t.Helper()

	code, err := totp.At(secret, at)
	if err != nil {
		t.Fatal(err)
	}

	return code
}

// enableTwoFactor turns two-step sign-in on for user through the account
// page, and returns the secret and the recovery codes.
func enableTwoFactor(t *testing.T, client *laraveltest.Client, user models.User) (string, []string) {
	t.Helper()

	client.ActingAs(&user).WithoutRedirects().
		PostJSON("/staff/account/two-factor", map[string]any{"current_password": "password"}).
		AssertValid().AssertRedirectToRoute("account.edit")
	secret := reload(t, client, user).TwoFactorSecret.Value

	client.ActingAs(&user).WithoutRedirects().
		PutJSON("/staff/account/two-factor", map[string]any{"code": codeAt(t, secret, client.Now())}).
		AssertValid().AssertRedirectToRoute("account.edit")
	codes := client.ActingAs(&user).Get("/staff/account").Prop[[]string]("two_factor.recovery_codes")

	// Later sign-ins start from the next time step.
	client.Travel(30 * time.Second)

	return secret, codes
}

func signIn(client *laraveltest.Client, user models.User) *webtest.Response {
	return client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})
}

func TestTurningOnTwoStepSignIn(t *testing.T) {
	client := newClient(t)
	client.TravelTo(twoFactorNow)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).Get("/staff/account").AssertOK().
		AssertProp("two_factor.enabled", false).
		AssertProp("two_factor.pending", nil)

	// It needs the password.
	client.ActingAs(&owner).PostJSON("/staff/account/two-factor", map[string]any{"current_password": "wrong"}).
		AssertUnprocessable().AssertInvalid("current_password")

	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/staff/account/two-factor", map[string]any{"current_password": "password"}).AssertValid()
	secret := reload(t, client, owner).TwoFactorSecret.Value
	client.ActingAs(&owner).Get("/staff/account").
		AssertProp("two_factor.enabled", false).
		AssertProp("two_factor.pending.secret", secret).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where[string]("two_factor.pending.uri", func(uri string) bool {
				return strings.HasPrefix(uri, "otpauth://totp/") && strings.Contains(uri, "secret="+secret)
			}).Etc()
		})

	// The secret is encrypted with the app key.
	raw, err := db.Table("users").WhereEq("id", owner.ID).Value[string](client.Context(), "two_factor_secret")
	if err != nil || raw == "" || strings.Contains(raw, secret) {
		t.Fatalf("stored secret = %q, %v", raw, err)
	}

	client.ActingAs(&owner).PutJSON("/staff/account/two-factor", map[string]any{"code": "000000"}).
		AssertUnprocessable().AssertInvalid("code")
	client.ActingAs(&owner).WithoutRedirects().
		PutJSON("/staff/account/two-factor", map[string]any{"code": codeAt(t, secret, client.Now())}).
		AssertValid()

	page := client.ActingAs(&owner).Get("/staff/account").AssertProp("two_factor.enabled", true).AssertProp("two_factor.codes_left", 10)
	codes := page.Prop[[]string]("two_factor.recovery_codes")
	if len(codes) != 10 {
		t.Fatalf("recovery codes = %v", codes)
	}
	// They're shown once, and kept only as hashes.
	client.ActingAs(&owner).Get("/staff/account").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("two_factor.recovery_codes", 0).Etc()
	})
	stored, err := db.Table("users").WhereEq("id", owner.ID).Value[string](client.Context(), "two_factor_recovery_codes")
	if err != nil || strings.Contains(stored, codes[0]) || strings.Contains(stored, strings.ReplaceAll(codes[0], "-", "")) {
		t.Fatalf("stored recovery codes = %q, %v", stored, err)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": owner.ID, "action": "two_factor.enabled"})
}

func TestSignInAsksForTheCodeAfterThePassword(t *testing.T) {
	client := newClient(t)
	client.TravelTo(twoFactorNow)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	secret, _ := enableTwoFactor(t, client, staff)
	client = client.NewBrowser()

	signIn(client, staff).AssertRedirectToRoute("login.two-factor").AssertGuest()
	client.WithoutRedirects().Get("/staff").AssertRedirect("/login")
	client.Get("/login/two-factor").AssertOK().AssertInertia("Staff/TwoFactorChallenge")

	code := codeAt(t, secret, client.Now())
	client.From("/login/two-factor").Post("/login/two-factor", url.Values{"code": {"123456"}}).
		AssertRedirectBackWithErrors("code")
	client.WithoutRedirects().Post("/login/two-factor", url.Values{"code": {code}}).
		AssertRedirectToRoute("dashboard").
		AssertAuthenticatedAs(&staff)
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": staff.ID, "action": "auth.login"})
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": staff.ID, "action": "auth.two_factor_failed"})

	// The same code can't sign in twice.
	other := client.NewBrowser()
	signIn(other, staff).AssertRedirectToRoute("login.two-factor")
	other.From("/login/two-factor").Post("/login/two-factor", url.Values{"code": {code}}).
		AssertRedirectBackWithErrors("code").AssertGuest()
}

func TestTheCodePageNeedsThePasswordFirst(t *testing.T) {
	client := newClient(t)

	client.WithoutRedirects().Get("/login/two-factor").AssertRedirect("/login")
	client.WithoutRedirects().Post("/login/two-factor", url.Values{"code": {"123456"}}).AssertRedirect("/login")
}

func TestARecoveryCodeSignsInOnce(t *testing.T) {
	client := newClient(t)
	client.TravelTo(twoFactorNow)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	_, codes := enableTwoFactor(t, client, owner)

	first := client.NewBrowser()
	signIn(first, owner)
	first.WithoutRedirects().Post("/login/two-factor", url.Values{"recovery_code": {strings.ToLower(codes[3])}}).
		AssertRedirectToRoute("dashboard").AssertAuthenticatedAs(&owner)
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": owner.ID, "action": "two_factor.recovery_used"})
	if left := len(reload(t, client, owner).TwoFactorRecoveryCodes.V); left != 9 {
		t.Fatalf("codes left = %d", left)
	}

	again := client.NewBrowser()
	signIn(again, owner)
	again.From("/login/two-factor").Post("/login/two-factor", url.Values{"recovery_code": {codes[3]}}).
		AssertRedirectBackWithErrors("recovery_code").AssertGuest()
}

func TestTooManyWrongCodesStartTheSignInAgain(t *testing.T) {
	client := newClient(t)
	client.TravelTo(twoFactorNow)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	enableTwoFactor(t, client, staff)
	client = client.NewBrowser()

	signIn(client, staff)
	for range 4 {
		client.From("/login/two-factor").Post("/login/two-factor", url.Values{"code": {"000000"}}).
			AssertRedirectBackWithErrors("code")
	}
	client.WithoutRedirects().Post("/login/two-factor", url.Values{"code": {"000000"}}).AssertRedirect("/login")
	client.WithoutRedirects().Get("/login/two-factor").AssertRedirect("/login")
}

func TestTheCodeMustComeWithinFiveMinutes(t *testing.T) {
	client := newClient(t)
	client.TravelTo(twoFactorNow)
	shop := openShop(t, client)
	staff := staffOf(client, shop)
	secret, _ := enableTwoFactor(t, client, staff)
	client = client.NewBrowser()

	signIn(client, staff)
	client.Travel(6 * time.Minute)
	client.WithoutRedirects().Post("/login/two-factor", url.Values{"code": {codeAt(t, secret, client.Now())}}).
		AssertRedirect("/login").AssertGuest()
}

func TestTurningTwoStepSignInOffNeedsThePassword(t *testing.T) {
	client := newClient(t)
	client.TravelTo(twoFactorNow)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	enableTwoFactor(t, client, owner)

	client.ActingAs(&owner).DeleteJSON("/staff/account/two-factor", map[string]any{"current_password": "nope"}).
		AssertUnprocessable().AssertInvalid("current_password")
	client.ActingAs(&owner).WithoutRedirects().
		DeleteJSON("/staff/account/two-factor", map[string]any{"current_password": "password"}).AssertValid()

	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "two_factor_secret": nil, "two_factor_confirmed_at": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": owner.ID, "action": "two_factor.disabled"})
	signIn(client.NewBrowser(), owner).AssertRedirectToRoute("dashboard")
}

func TestNewRecoveryCodesReplaceTheOldOnes(t *testing.T) {
	client := newClient(t)
	client.TravelTo(twoFactorNow)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	_, old := enableTwoFactor(t, client, owner)

	client.ActingAs(&owner).WithoutRedirects().
		PostJSON("/staff/account/two-factor/recovery-codes", map[string]any{"current_password": "password"}).AssertValid()
	fresh := client.ActingAs(&owner).Get("/staff/account").Prop[[]string]("two_factor.recovery_codes")
	if len(fresh) != 10 || fresh[0] == old[0] {
		t.Fatalf("new codes = %v", fresh)
	}

	browser := client.NewBrowser()
	signIn(browser, owner)
	browser.From("/login/two-factor").Post("/login/two-factor", url.Values{"recovery_code": {old[0]}}).
		AssertRedirectBackWithErrors("recovery_code")
	browser.WithoutRedirects().Post("/login/two-factor", url.Values{"recovery_code": {fresh[0]}}).
		AssertAuthenticatedAs(&owner)
}

func TestOnlyAPlatformAdminTurnsOffSomeoneElsesTwoStepSignIn(t *testing.T) {
	client := newClient(t)
	client.TravelTo(twoFactorNow)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	staff := staffOf(client, shop)
	enableTwoFactor(t, client, staff)

	client.ActingAs(&owner).PostJSON("/admin/two-factor/reset", map[string]any{"email": staff.Email}).AssertForbidden()

	admin := platformAdmin(client)
	client.ActingAs(&admin).PostJSON("/admin/two-factor/reset", map[string]any{"email": "nobody@example.com"}).
		AssertUnprocessable().AssertInvalid("email")
	client.ActingAs(&admin).WithoutRedirects().
		PostJSON("/admin/two-factor/reset", map[string]any{"email": strings.ToUpper(staff.Email)}).AssertValid()

	client.AssertDatabaseHas("users", db.Values{"id": staff.ID, "two_factor_confirmed_at": nil, "two_factor_secret": nil})
	client.AssertDatabaseHas("audit_logs", db.Values{"user_id": admin.ID, "shop_id": shop.ID, "action": "two_factor.reset_by_admin"})
	signIn(client.NewBrowser(), staff).AssertRedirectToRoute("dashboard")
}

func TestDemoLoginsCantTurnOnTwoStepSignIn(t *testing.T) {
	client := demoClient(t)
	client.Seed()
	staff := demoUser(t, client, "staff@chhapo.test")

	client.ActingAs(&staff).Get("/staff/account").AssertProp("two_factor.demo_locked", true)
	client.ActingAs(&staff).PostJSON("/staff/account/two-factor", map[string]any{"current_password": "password"}).
		AssertUnprocessable().AssertInvalid("two_factor")
	client.AssertDatabaseHas("users", db.Values{"id": staff.ID, "two_factor_secret": nil})
}
