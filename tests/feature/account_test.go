package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
)

func TestEveryoneSeesTheirAccount(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.ActingAs(&user).Get("/staff/account").
		AssertOK().
		AssertInertia("Staff/Account").
		AssertProp("user.id", user.ID).
		AssertProp("shop.id", shop.ID).
		AssertDontSee(`"password"`)
}

func TestAnAccountWithoutAShopStillHasAnAccountPage(t *testing.T) {
	client := newClient(t)
	user := platformAdmin(client)

	client.ActingAs(&user).Get("/staff/account").AssertOK().AssertProp("shop", nil)
}

func TestGuestsHaveNoAccountPage(t *testing.T) {
	client := newClient(t)

	client.WithoutRedirects().Get("/staff/account").AssertRedirect("/login")
	client.PutJSON("/staff/account", map[string]any{"name": "X", "email": "x@example.com"}).AssertUnauthorized()
}

func TestUsersCanRenameThemselvesWithoutTheirPassword(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.ActingAs(&user).WithoutRedirects().
		PutJSON("/staff/account", map[string]any{"name": "Gita Rai", "email": user.Email}).
		AssertRedirectToRoute("account.edit")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Gita Rai", "email": user.Email})
}

func TestChangingYourEmailNeedsYourPassword(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.ActingAs(&user).
		PutJSON("/staff/account", map[string]any{"name": user.Name, "email": "new@example.com"}).
		AssertUnprocessable().AssertInvalid("current_password")
	client.ActingAs(&user).
		PutJSON("/staff/account", map[string]any{"name": user.Name, "email": "new@example.com", "current_password": "wrong-one"}).
		AssertUnprocessable().AssertInvalid("current_password")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": user.Email})

	client.ActingAs(&user).WithoutRedirects().
		PutJSON("/staff/account", map[string]any{"name": user.Name, "email": "New@Example.com", "current_password": "password"}).
		AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "new@example.com"})
}

func TestYourEmailMustBeValidAndFree(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	other := client.Create(factories.User)

	client.ActingAs(&user).
		PutJSON("/staff/account", map[string]any{"name": "", "email": "nope"}).
		AssertUnprocessable().AssertInvalid("name", "email")
	client.ActingAs(&user).
		PutJSON("/staff/account", map[string]any{"name": user.Name, "email": other.Email, "current_password": "password"}).
		AssertUnprocessable().AssertInvalidMessage("email", "already has an account")
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.ActingAs(&user).WithoutRedirects().PutJSON("/staff/account/password", map[string]any{
		"current_password": "password", "password": "a-better-secret", "password_confirmation": "a-better-secret",
	}).AssertRedirectToRoute("account.edit")

	assertPassword(t, client, user, "a-better-secret")
}

func TestChangingAPasswordNeedsTheCurrentOneAndAConfirmation(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	client.ActingAs(&user).PutJSON("/staff/account/password", map[string]any{
		"current_password": "not-it", "password": "a-better-secret", "password_confirmation": "a-better-secret",
	}).AssertUnprocessable().AssertInvalid("current_password")
	client.ActingAs(&user).PutJSON("/staff/account/password", map[string]any{
		"current_password": "password", "password": "short", "password_confirmation": "short",
	}).AssertUnprocessable().AssertInvalid("password")
	client.ActingAs(&user).PutJSON("/staff/account/password", map[string]any{
		"current_password": "password", "password": "a-better-secret", "password_confirmation": "a-typo",
	}).AssertUnprocessable().AssertInvalid("password")

	assertPassword(t, client, user, "password")
}

func TestPasswordGuessesAreRateLimited(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)

	body := map[string]any{"current_password": "guess", "password": "a-better-secret", "password_confirmation": "a-better-secret"}
	for range 6 {
		client.ActingAs(&user).PutJSON("/staff/account/password", body).AssertUnprocessable()
	}
	client.ActingAs(&user).PutJSON("/staff/account/password", body).AssertTooManyRequests()
}
