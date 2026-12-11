package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
)

func TestOwnersSeeTheirTeam(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	owner := ownerOf(client, shop)
	member := staffOf(client, shop)
	staffOf(client, other)

	client.ActingAs(&owner).Get("/staff/team").
		AssertOK().
		AssertInertia("Staff/Team").
		AssertProp("shop.id", shop.ID).
		AssertProp("me", owner.ID).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("members", 2)
		}).
		AssertSee(member.Email).
		AssertDontSee(`"password"`)
}

func TestStaffCantManageTheTeam(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	user := staffOf(client, shop)
	colleague := staffOf(client, shop)

	client.ActingAs(&user).Get("/staff/team").AssertForbidden()
	client.ActingAs(&user).PostJSON("/staff/team", map[string]any{
		"name": "Ram", "email": "ram@example.com", "password": "long-enough", "role": "owner",
	}).AssertForbidden()
	client.ActingAs(&user).PatchJSON(memberPath(colleague), map[string]any{"role": "owner"}).AssertForbidden()
	client.ActingAs(&user).DeleteJSON(memberPath(colleague)).AssertForbidden()

	client.AssertDatabaseMissing("users", db.Values{"email": "ram@example.com"})
	client.AssertDatabaseHas("users", db.Values{"id": colleague.ID, "role": "staff"})
}

func TestAUserWithoutAShopHasNoTeam(t *testing.T) {
	client := newClient(t)
	user := platformAdmin(client)

	client.ActingAs(&user).Get("/staff/team").AssertForbidden()
}

func TestOwnersCanAddStaff(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).WithoutRedirects().PostJSON("/staff/team", map[string]any{
		"name": "Ram Thapa", "email": "Ram@Example.com", "password": "counter-pass-1", "role": "staff",
	}).AssertRedirectToRoute("team.index")

	client.AssertDatabaseHas("users", db.Values{
		"name": "Ram Thapa", "email": "ram@example.com", "shop_id": shop.ID, "role": "staff", "super_admin": false,
	})

	client.WithoutRedirects().
		Post("/login", map[string][]string{"email": {"ram@example.com"}, "password": {"counter-pass-1"}}).
		AssertRedirectToRoute("dashboard").
		AssertAuthenticated()
}

func TestANewMemberNeedsValidDetails(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)

	client.ActingAs(&owner).PostJSON("/staff/team", map[string]any{
		"name": "", "email": "not-an-email", "password": "short", "role": "admin",
	}).AssertUnprocessable().AssertInvalid("name", "email", "password", "role")

	client.ActingAs(&owner).PostJSON("/staff/team", map[string]any{
		"name": "Copy", "email": owner.Email, "password": "long-enough", "role": "staff",
	}).AssertUnprocessable().AssertInvalidMessage("email", "already has an account")

	client.AssertDatabaseCount("users", 1)
}

func TestOwnersCanChangeARole(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	member := staffOf(client, shop)

	client.ActingAs(&owner).WithoutRedirects().
		PatchJSON(memberPath(member), map[string]any{"role": "owner"}).
		AssertRedirectToRoute("team.index")
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "role": "owner"})

	client.ActingAs(&owner).WithoutRedirects().
		PatchJSON(memberPath(member), map[string]any{"role": "staff"}).
		AssertValid()
	client.AssertDatabaseHas("users", db.Values{"id": member.ID, "role": "staff"})

	client.ActingAs(&owner).PatchJSON(memberPath(member), map[string]any{"role": "boss"}).
		AssertUnprocessable().AssertInvalid("role")
}

func TestOwnersCantChangeTheirOwnRoleOrRemoveThemselves(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	ownerOf(client, shop)

	client.ActingAs(&owner).PatchJSON(memberPath(owner), map[string]any{"role": "staff"}).AssertForbidden()
	client.ActingAs(&owner).DeleteJSON(memberPath(owner)).AssertForbidden()
	client.ActingAs(&owner).PutJSON(memberPath(owner)+"/password", map[string]any{
		"password": "brand-new-pass", "password_confirmation": "brand-new-pass",
	}).AssertForbidden()

	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "role": "owner"})
	assertPassword(t, client, owner, "password")
}

func TestOwnersCanRemoveAMember(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	member := staffOf(client, shop)
	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))

	client.ActingAs(&owner).WithoutRedirects().
		DeleteJSON(memberPath(member)).
		AssertRedirectToRoute("team.index")

	client.AssertModelMissing(&member)
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID})
}

func TestOwnersCanRemoveAnotherOwner(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	partner := ownerOf(client, shop)

	client.ActingAs(&owner).WithoutRedirects().DeleteJSON(memberPath(partner)).AssertValid()

	client.AssertModelMissing(&partner)
	client.AssertModelExists(&owner)
}

func TestOwnersCanResetAMembersPassword(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	member := staffOf(client, shop)

	client.ActingAs(&owner).PutJSON(memberPath(member)+"/password", map[string]any{
		"password": "short", "password_confirmation": "short",
	}).AssertUnprocessable().AssertInvalid("password")
	client.ActingAs(&owner).PutJSON(memberPath(member)+"/password", map[string]any{
		"password": "brand-new-pass", "password_confirmation": "something-else",
	}).AssertUnprocessable().AssertInvalid("password")
	assertPassword(t, client, member, "password")

	client.ActingAs(&owner).WithoutRedirects().PutJSON(memberPath(member)+"/password", map[string]any{
		"password": "brand-new-pass", "password_confirmation": "brand-new-pass",
	}).AssertRedirectToRoute("team.index")

	assertPassword(t, client, member, "brand-new-pass")
}

func TestOwnersCantManageAnotherShopsPeople(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	other := openShop(t, client)
	owner := ownerOf(client, shop)
	stranger := staffOf(client, other)
	strangerOwner := ownerOf(client, other)

	client.ActingAs(&owner).PatchJSON(memberPath(stranger), map[string]any{"role": "owner"}).AssertNotFound()
	client.ActingAs(&owner).DeleteJSON(memberPath(strangerOwner)).AssertNotFound()
	client.ActingAs(&owner).PutJSON(memberPath(stranger)+"/password", map[string]any{
		"password": "brand-new-pass", "password_confirmation": "brand-new-pass",
	}).AssertNotFound()
	client.ActingAs(&owner).PatchJSON("/staff/team/999999", map[string]any{"role": "owner"}).AssertNotFound()

	client.AssertDatabaseHas("users", db.Values{"id": stranger.ID, "role": "staff", "shop_id": other.ID})
	client.AssertModelExists(&strangerOwner)
	assertPassword(t, client, stranger, "password")
}

func TestOwnersCantTouchShoplessAdmins(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	admin := platformAdmin(client)

	client.ActingAs(&owner).DeleteJSON(memberPath(admin)).AssertNotFound()
	client.AssertModelExists(&admin)
}

func TestTheTeamPagesAreRateLimited(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	member := staffOf(client, shop)

	body := map[string]any{"password": "short", "password_confirmation": "short"}
	for range 6 {
		client.ActingAs(&owner).PutJSON(memberPath(member)+"/password", body).AssertUnprocessable()
	}
	client.ActingAs(&owner).PutJSON(memberPath(member)+"/password", body).AssertTooManyRequests()
}

func TestAShopKeepsItsLastOwner(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	staffOf(client, shop)

	if err := actions.ChangeRole(client.Context(), &owner, models.Staff); !errors.Is(err, actions.ErrLastOwner) {
		t.Errorf("demoting the last owner: got %v, want ErrLastOwner", err)
	}
	if err := actions.RemoveMember(client.Context(), owner); !errors.Is(err, actions.ErrLastOwner) {
		t.Errorf("removing the last owner: got %v, want ErrLastOwner", err)
	}
	client.AssertDatabaseHas("users", db.Values{"id": owner.ID, "role": "owner"})

	partner := ownerOf(client, shop)
	if err := actions.ChangeRole(client.Context(), &owner, models.Staff); err != nil {
		t.Errorf("demoting an owner with a partner: %v", err)
	}
	if err := actions.RemoveMember(client.Context(), partner); !errors.Is(err, actions.ErrLastOwner) {
		t.Errorf("removing the remaining owner: got %v, want ErrLastOwner", err)
	}
}
