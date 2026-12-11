package queue

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// MaxOpenOrders is how many open orders the queue page loads.
const MaxOpenOrders = 200

// Index is the shop's live print queue: every open order, oldest first, plus
// the orders finished in the last day.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.ShopID == nil && user.SuperAdmin {
		return web.RedirectRoute("admin")
	}
	if user.ShopID == nil {
		return web.Abortf(403, "Your account isn't linked to a shop yet.")
	}

	shop, err := model.Find[models.Shop](r, *user.ShopID)
	if err != nil {
		return web.Fail(err)
	}

	open, err := model.Query[models.Order]().
		With("items.upload", "service_lines").
		WhereEq("shop_id", shop.ID).
		WhereIn("status", models.OpenStatuses).
		OrderBy("created_at").
		OrderBy("id").
		Limit(MaxOpenOrders).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// When more orders are open than the queue shows, say how many, so a
	// flood of orders can't hide new ones without staff noticing.
	openTotal := len(open)
	if len(open) == MaxOpenOrders {
		openTotal, err = model.Query[models.Order]().WhereEq("shop_id", shop.ID).WhereIn("status", models.OpenStatuses).Count(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	finished, err := model.Query[models.Order]().
		WhereEq("shop_id", shop.ID).
		WhereIn("status", []models.OrderStatus{models.Collected, models.Cancelled}).
		WhereGe("updated_at", date.Now(r).AddDate(0, 0, -1)).
		Latest("updated_at").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Staff/Queue", inertia.Props{
		"shop":     shop,
		"open":     open,
		"finished": finished,
		"is_owner": user.Role == models.Owner,
		// open_total > len(open) means the queue is cut off at MaxOpenOrders.
		"open_total": openTotal,
	})
}
