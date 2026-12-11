package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/seeders"
	"app/models"
	"app/tests"
)

// S4: an owner can't reset, demote or remove a platform admin who works at
// their shop, so a shop owner can never take over an admin account.
func TestOwnersCantManageAnAdminWhoWorksAtTheirShop(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	admin := staffOf(client, shop, func(u *models.User) { u.SuperAdmin = true })

	client.ActingAs(&owner).PutJSON(memberPath(admin)+"/password", map[string]any{
		"password": "owner-chose-this", "password_confirmation": "owner-chose-this",
	}).AssertNotFound()
	client.ActingAs(&owner).PatchJSON(memberPath(admin), map[string]any{"role": "owner"}).AssertNotFound()
	client.ActingAs(&owner).DeleteJSON(memberPath(admin)).AssertNotFound()

	assertPassword(t, client, admin, "password")
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "role": "staff", "super_admin": true, "shop_id": shop.ID})
}

// An admin who is also an owner there can still manage their co-admins.
func TestAdminOwnersCanManageOtherAdminsAtTheirShop(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	boss := ownerOf(client, shop)
	client.AssertDatabaseHas("users", db.Values{"id": boss.ID})
	updateUser(t, client, boss, db.Values{"super_admin": true})
	boss = reload(t, client, boss)
	admin := staffOf(client, shop, func(u *models.User) { u.SuperAdmin = true })

	client.ActingAs(&boss).WithoutRedirects().
		PatchJSON(memberPath(admin), map[string]any{"role": "owner"}).
		AssertRedirectToRoute("team.index")
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "role": "owner"})
}

// S5: the seeder never turns an existing account into an admin, and fails
// loudly instead of quietly doing nothing.
func TestTheSeederNeverPromotesAnExistingAccount(t *testing.T) {
	t.Setenv("SEED_ADMIN_EMAIL", "taken@example.com")
	t.Setenv("SEED_ADMIN_PASSWORD", "admin-secret-1")
	client := newClient(t)
	shop := openShop(t, client)
	member := staffOf(client, shop, func(u *models.User) { u.Email = "taken@example.com" })

	client.Command("db:seed --force").AssertFailed().AssertErrorOutputContains("won't promote")

	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "super_admin": false})
	assertPassword(t, client, member, "password")
}

func TestTheSeederLeavesAnExistingAdminAlone(t *testing.T) {
	t.Setenv("SEED_ADMIN_EMAIL", "boss@example.com")
	t.Setenv("SEED_ADMIN_PASSWORD", "a-new-password-1")
	client := newClient(t)
	admin := platformAdmin(client)
	updateUser(t, client, admin, db.Values{"email": "boss@example.com"})

	client.Command("db:seed --force").AssertSuccessful()

	client.AssertDatabaseCount("users", 3) // the admin and the two demo logins
	assertPassword(t, client, admin, "password")
}

func TestTheSeederRefusesAShortAdminPassword(t *testing.T) {
	t.Setenv("SEED_ADMIN_EMAIL", "boss@example.com")
	t.Setenv("SEED_ADMIN_PASSWORD", "short")
	client := newClient(t)

	client.Command("db:seed --force").AssertFailed()
	client.AssertDatabaseMissing("users", db.Values{"email": "boss@example.com"})
}

// S3: production seeds no demo shop or demo logins, and refuses the default
// password for an admin.
func TestProductionSeedsNoDemoData(t *testing.T) {
	t.Setenv("SEED_ADMIN_EMAIL", "")
	t.Setenv("SEED_ADMIN_PASSWORD", "")
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"APP_ENV":   "production",
		"APP_DEBUG": "false",
	}))

	client.Command("db:seed --force").AssertSuccessful()

	client.AssertDatabaseCount("shops", 0)
	client.AssertDatabaseCount("users", 0)
}

func TestProductionRefusesADefaultAdminPassword(t *testing.T) {
	t.Setenv("SEED_ADMIN_EMAIL", "boss@example.com")
	t.Setenv("SEED_ADMIN_PASSWORD", "password")
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"APP_ENV":   "production",
		"APP_DEBUG": "false",
	}))

	client.Command("db:seed --force").AssertFailed()
	client.AssertDatabaseCount("users", 0)
}

func TestWeakPasswordsAreNamed(t *testing.T) {
	cases := map[string]string{
		"":               "is empty",
		"short":          "is shorter than 8 characters",
		"Password":       `is "password"`,
		"a-long-secret!": "",
	}
	for password, want := range cases {
		if got := seeders.WeakPassword(password); got != want {
			t.Errorf("WeakPassword(%q) = %q, want %q", password, got, want)
		}
	}
}

func TestAdminCreateMakesAPlatformAdmin(t *testing.T) {
	client := newClient(t)

	client.Command(`admin:create --name "Asha Gurung" Asha@Example.com`,
		laraveltest.Answer("Password for asha@example.com", "a-long-secret-1"),
	).AssertSuccessful().AssertErrorOutputContains("Created platform admin asha@example.com")

	client.AssertDatabaseHas("users", db.Values{
		"email": "asha@example.com", "name": "Asha Gurung", "super_admin": true, "shop_id": nil,
	})
	created := findUser(t, client, "asha@example.com")
	assertPassword(t, client, created, "a-long-secret-1")
}

func TestAdminCreateWontTakeOverAnExistingAccount(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	member := staffOf(client, shop, func(u *models.User) { u.Email = "member@example.com" })

	client.Command("admin:create member@example.com").AssertFailed().AssertErrorOutputContains("--promote")
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "super_admin": false})

	client.Command("admin:create --promote member@example.com").AssertSuccessful()
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "super_admin": true, "shop_id": shop.ID})
	assertPassword(t, client, member, "password")

	client.Command("admin:create member@example.com").AssertSuccessful().AssertErrorOutputContains("already a platform admin")
}

func updateUser(t *testing.T, client *laraveltest.Client, user models.User, values db.Values) {
	t.Helper()

	if _, err := db.Table("users").WhereEq("id", user.ID).Update(client.Context(), values); err != nil {
		t.Fatalf("update user: %v", err)
	}
}

func findUser(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()

	var found models.User
	rows, err := db.Table("users").Select("id").WhereEq("email", email).Get[struct{ ID int64 }](client.Context())
	if err != nil || len(rows) != 1 {
		t.Fatalf("find user %s: %v (%d rows)", email, err, len(rows))
	}
	found.ID = rows[0].ID

	return reload(t, client, found)
}
