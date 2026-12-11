package models

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// StaffShop loads the shop the signed-in user works at and, when ability
// isn't nil, checks it against that shop. Every staff page loads its shop
// through here, so the checks can't drift apart.
//
//	shop, err := models.StaffShop(r, models.ManageShopSettings)
func StaffShop(r *web.Request, ability func(*Shop) auth.Ability[User]) (Shop, error) {
	user := CurrentUser(r)
	if user == nil || user.ShopID == nil {
		return Shop{}, &web.Error{Status: http.StatusForbidden, Message: "Your account isn't linked to a shop yet."}
	}

	shop, err := model.Find[Shop](r, *user.ShopID)
	if err != nil {
		return Shop{}, err
	}

	if ability != nil {
		if err := auth.Authorize(r, ability(&shop)); err != nil {
			return Shop{}, err
		}
	}

	return shop, nil
}

// ViewReports lets a shop's owners see its takings.
func ViewReports(shop *Shop) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.WorksAt(shop.ID) && user.Role == Owner)
	}
}
