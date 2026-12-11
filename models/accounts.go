package models

import (
	"context"

	"go.laravel.com/auth"
)

// ManageTeam lets a shop's owners see and change who works there.
func ManageTeam(shop *Shop) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.WorksAt(shop.ID) && user.Role == Owner)
	}
}

// ManageMember lets an owner change someone else on their own shop's team.
// Another shop's people are hidden rather than refused, so an owner can't
// learn which accounts exist elsewhere.
func ManageMember(member *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if member.ShopID == nil || !user.WorksAt(*member.ShopID) {
			return auth.DenyAsNotFound()
		}
		// A platform admin who also works at a shop is managed by other
		// platform admins only, so a co-owner can't take over their account.
		if member.SuperAdmin && !user.SuperAdmin {
			return auth.DenyAsNotFound()
		}
		if user.Role != Owner {
			return auth.Deny("Only the shop's owners can manage its team.")
		}
		if user.ID == member.ID {
			return auth.Deny("You can't change your own access here. Use your account page, or ask another owner.")
		}

		return nil
	}
}

// AdministerPlatform lets Chhapo's own admins open shops and switch them on
// and off.
func AdministerPlatform() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.SuperAdmin)
	}
}
