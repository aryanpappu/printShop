package shoporders

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateOrder struct {
	Status        validation.Sometimes[models.OrderStatus]   `json:"status"`
	PaymentStatus validation.Sometimes[models.PaymentStatus] `json:"payment_status"`
}

func (f *UpdateOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.Pending, models.Printing, models.Ready, models.Collected, models.Cancelled)),
		rule.Field(&f.PaymentStatus, rule.In(models.Unpaid, models.Paid)),
	)
}

// Update moves an order along the queue or marks it paid at the counter.
func Update(r *web.Request) *web.Response {
	order, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateOrder]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{}
	if form.Status.Present {
		if !order.Status.CanMoveTo(form.Status.Value) {
			return web.Invalid("status", "This order can't move from "+string(order.Status)+" to "+string(form.Status.Value)+".")
		}
		values["status"] = form.Status.Value
	}
	if form.PaymentStatus.Present {
		values["payment_status"] = form.PaymentStatus.Value
	}

	if err := model.Update(r, &order, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Order "+order.Code+" updated.")

	return web.Back()
}

// Find loads an order from the route, but only from the signed-in user's own
// shop, so staff never learn whether another shop's order exists.
func Find(r *web.Request) (models.Order, error) {
	user := models.CurrentUser(r)
	shopID := int64(0)
	if user.ShopID != nil {
		shopID = *user.ShopID
	}

	return model.Query[models.Order]().WhereEq("shop_id", shopID).FromRoute(r, "order")
}
