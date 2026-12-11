package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// ErrLastOwner means a change would leave a shop with nobody who can manage it.
var ErrLastOwner = errors.New("a shop must keep at least one owner")

// NewAccount is a person to sign up with a password that someone else chose
// for them.
type NewAccount struct {
	Name     string
	Email    string
	Password string
	Role     models.Role
}

// OpenShopWithOwner opens a shop and creates the account of its first owner,
// both or neither.
func OpenShopWithOwner(ctx context.Context, shop *models.Shop, owner NewAccount) (models.User, error) {
	var user models.User
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := OpenShop(ctx, shop); err != nil {
			return err
		}

		owner.Role = models.Owner
		var err error
		user, err = AddMember(ctx, *shop, owner)

		return err
	})

	return user, err
}

// AddMember creates an account that works at shop.
func AddMember(ctx context.Context, shop models.Shop, account NewAccount) (models.User, error) {
	hashed, err := hash.Make(ctx, account.Password)
	if err != nil {
		return models.User{}, fmt.Errorf("add member: %w", err)
	}

	user := models.User{
		ShopID:   &shop.ID,
		Role:     account.Role,
		Name:     account.Name,
		Email:    account.Email,
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		return models.User{}, fmt.Errorf("add member: %w", err)
	}

	return user, nil
}

// ChangeRole moves a member between staff and owner, refusing to demote a
// shop's last owner.
func ChangeRole(ctx context.Context, member *models.User, role models.Role) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if member.Role == models.Owner && role != models.Owner {
			if err := keepAnOwner(ctx, *member); err != nil {
				return err
			}
		}

		return model.Update(ctx, member, db.Values{"role": role})
	})
}

// RemoveMember deletes a member's account, refusing to remove a shop's last
// owner. Orders don't belong to accounts, so the shop's history stays.
func RemoveMember(ctx context.Context, member models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if member.Role == models.Owner {
			if err := keepAnOwner(ctx, member); err != nil {
				return err
			}
		}

		return model.Delete(ctx, &member)
	})
}

// keepAnOwner locks the shop's owners and checks that one other than member
// would remain, so two owners can't demote each other at the same moment.
func keepAnOwner(ctx context.Context, member models.User) error {
	if member.ShopID == nil {
		return nil
	}

	owners, err := model.Query[models.User]().
		WhereEq("shop_id", *member.ShopID).
		WhereEq("role", models.Owner).
		LockForUpdate().
		Pluck[int64](ctx, "id")
	if err != nil {
		return fmt.Errorf("check owners: %w", err)
	}

	for _, id := range owners {
		if id != member.ID {
			return nil
		}
	}

	return ErrLastOwner
}
