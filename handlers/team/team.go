package team

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/audit"
)

type StoreMember struct {
	Name     string      `json:"name"`
	Email    string      `json:"email" transform:"lowercase"`
	Password string      `json:"password"`
	Role     models.Role `json:"role"`
}

func (f *StoreMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255),
			rule.Unique("users", "email").IgnoreCase().Message("This email can't be used for a new account. Please use another one.")),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
		rule.Field(&f.Role, rule.Required, rule.In(models.Staff, models.Owner)),
	)
}

type UpdateMember struct {
	Role models.Role `json:"role"`
}

func (f *UpdateMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.Staff, models.Owner)),
	)
}

// Index lists everyone who works at the owner's shop.
func Index(r *web.Request) *web.Response {
	shop, err := OwnShop(r)
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.User]().
		WhereEq("shop_id", shop.ID).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Staff/Team", inertia.Props{
		"shop":    shop,
		"members": members,
		"me":      models.CurrentUser(r).ID,
	})
}

func Store(r *web.Request) *web.Response {
	shop, err := OwnShop(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreMember]()
	if err != nil {
		return web.Fail(err)
	}

	member, err := actions.AddMember(r, shop, actions.NewAccount{
		Name:     form.Name,
		Email:    form.Email,
		Password: form.Password,
		Role:     form.Role,
	})
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action: audit.TeamAdded, SubjectType: "user", SubjectID: audit.ID(member.ID),
		Details: map[string]any{"name": member.Name, "email": member.Email, "role": string(member.Role)},
	})
	inertia.Flash(r, "toast", member.Name+" can now log in.")

	return web.RedirectRoute("team.index")
}

// Update changes a member's role.
func Update(r *web.Request) *web.Response {
	member, err := FindMember(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateMember]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ChangeRole(r, &member, form.Role)
	if errors.Is(err, actions.ErrLastOwner) {
		return web.Invalid("role", "The shop needs at least one owner.")
	}
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action: audit.TeamUpdated, SubjectType: "user", SubjectID: audit.ID(member.ID),
		Details: map[string]any{"name": member.Name, "role": string(form.Role)},
	})
	inertia.Flash(r, "toast", member.Name+" is now "+roleName(form.Role)+".")

	return web.RedirectRoute("team.index")
}

// Destroy removes a member's account.
func Destroy(r *web.Request) *web.Response {
	member, err := FindMember(r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.RemoveMember(r, member)
	if errors.Is(err, actions.ErrLastOwner) {
		return web.Invalid("member", "The shop needs at least one owner.")
	}
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action: audit.TeamRemoved, SubjectType: "user", SubjectID: audit.ID(member.ID),
		Details: map[string]any{"name": member.Name, "email": member.Email},
	})
	inertia.Flash(r, "toast", member.Name+" was removed from the team.")

	return web.RedirectRoute("team.index")
}

// OwnShop loads the signed-in owner's shop.
func OwnShop(r *web.Request) (models.Shop, error) {
	return models.StaffShop(r, models.ManageTeam)
}

// FindMember loads the team member the route names, if the signed-in owner
// may manage them.
func FindMember(r *web.Request) (models.User, error) {
	member, err := model.FromRoute[models.User](r, "member")
	if err != nil {
		return models.User{}, err
	}

	if err := auth.Authorize(r, models.ManageMember(&member)); err != nil {
		return models.User{}, err
	}

	return member, nil
}

func roleName(role models.Role) string {
	if role == models.Owner {
		return "an owner"
	}

	return "staff"
}
