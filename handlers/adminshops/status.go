package adminshops

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/audit"
)

type UpdateStatus struct {
	Status models.ShopStatus `json:"status"`
}

func (UpdateStatus) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.AdministerPlatform())
}

func (f *UpdateStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.ShopActive, models.ShopSuspended)),
	)
}

// Status approves a shop that signed up itself, suspends a shop, or lets a
// suspended shop trade again. Approving also switches its online orders on,
// so customers can order straight away; its owner can switch them off.
// Suspending stops online orders and takes the shop off the directory; its
// staff can still sign in and see their orders.
func Status(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateStatus]()
	if err != nil {
		return web.Fail(err)
	}

	shop, err := model.FromRoute[models.Shop](r, "shop")
	if err != nil {
		return web.Fail(err)
	}
	previous := shop.Status

	values := db.Values{"status": form.Status}
	if form.Status == models.ShopActive && previous == models.ShopPending {
		values["accepting_orders"] = true
	}
	if err := model.Update(r, &shop, values); err != nil {
		return web.Fail(err)
	}

	action, message := audit.ShopSuspended, shop.Name+" is suspended. Customers can't order there."
	if form.Status == models.ShopActive {
		action, message = audit.ShopApproved, shop.Name+" is approved and taking online orders."
		if previous != models.ShopPending {
			message = shop.Name + " is active again."
		}
	}
	audit.Record(r, audit.Entry{
		Action: action, ShopID: new(shop.ID), SubjectType: "shop", SubjectID: audit.ID(shop.ID),
		Details: map[string]any{"from": string(previous), "to": string(form.Status)},
	})

	inertia.Flash(r, "toast", message)

	return web.RedirectRoute("admin")
}
