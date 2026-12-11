// Package counterorders lets staff enter walk-in jobs at the counter, so the
// shop's queue, history and takings include work that never came through the
// QR page.
package counterorders

import (
	"errors"
	"log/slog"
	"net/http"
	"uuid"

	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/handlers/orders"
	"app/models"
	"app/support/pricing"
)

type StoreCounterOrder struct {
	CustomerName  string             `json:"customer_name"`
	CustomerPhone string             `json:"customer_phone"`
	PaperSize     pricing.PaperSize  `json:"paper_size"`
	Note          *string            `json:"note"`
	Items         []CounterItem      `json:"items"`
	Services      []CounterService   `json:"services"`
	Status        models.OrderStatus `json:"status"`
	PaidNow       bool               `json:"paid_now"`
	// Student gives the shop's student rate; staff check the ID there and then.
	Student bool `json:"student"`
}

func (f *StoreCounterOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerName, rule.Max(100)),
		rule.Field(&f.CustomerPhone, rule.Max(20), rule.Regex(`^[0-9+\- ]*$`)),
		rule.Field(&f.PaperSize, rule.Required, rule.In(pricing.PaperSizes...)),
		rule.Field(&f.Note, rule.Max(500)),
		rule.Field(&f.Items, rule.Max(50)),
		rule.Field(&f.Services, rule.Max(50)),
		rule.Field(&f.Status, rule.Required, rule.In(models.Pending, models.Ready, models.Collected)),
	)
}

type CounterItem struct {
	UploadID  uuid.UUID         `json:"upload_id"`
	Copies    int64             `json:"copies"`
	ColorMode pricing.ColorMode `json:"color_mode"`
	Sides     pricing.Sides     `json:"sides"`
	Binding   pricing.Binding   `json:"binding"`
}

func (i *CounterItem) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.UploadID, rule.Required),
		rule.Field(&i.Copies, rule.Required, rule.Between[int64](1, 500)),
		rule.Field(&i.ColorMode, rule.Required, rule.In(pricing.ColorModes...)),
		rule.Field(&i.Sides, rule.Required, rule.In(pricing.AllSides...)),
		rule.Field(&i.Binding, rule.Required, rule.In(pricing.Bindings...)),
	)
}

type CounterService struct {
	ServiceID int64 `json:"service_id"`
	Quantity  int64 `json:"quantity"`
}

func (s *CounterService) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.ServiceID, rule.Required),
		rule.Field(&s.Quantity, rule.Required, rule.Between[int64](1, 10_000)),
	)
}

// Create is the counter form: the shop's active services and its print
// prices, for a live total while staff fill it in.
func Create(r *web.Request) *web.Response {
	shop, err := staffShop(r)
	if err != nil {
		return web.Fail(err)
	}

	services, err := model.Query[models.Service]().
		WhereEq("shop_id", shop.ID).
		WhereEq("active", true).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rates, err := shop.Rates(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	return inertia.Render("Staff/Orders/Create", inertia.Props{
		"shop":     shop,
		"services": services,
		"prices":   orders.PriceList(rates),
		"is_owner": user.Role == models.Owner,
	})
}

// Store saves a counter order and goes back to the queue, or to the order
// itself when it's already done, so staff can see what they charged.
func Store(r *web.Request) *web.Response {
	shop, err := staffShop(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreCounterOrder]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Items) == 0 && len(form.Services) == 0 {
		return web.Invalid("services", "Add at least one service or file.")
	}

	order, err := actions.PlaceCounterOrder(r, shop, toRequest(form))
	switch {
	case errors.Is(err, actions.ErrServiceUnavailable):
		return web.Invalid("services", err.Error())
	case errors.Is(err, actions.ErrUploadsUnavailable):
		return web.Invalid("items", err.Error())
	case errors.Is(err, pricing.ErrNoRate):
		return web.Invalid("items", "The shop has no price for one of the paper, colour, sides or binding options picked. Choose another, or set the price in Prices & QR.")
	case errors.Is(err, pricing.ErrTooLarge):
		return web.Invalid("services", "This order's total is too large. Check the quantities.")
	case err != nil:
		return web.Fail(err)
	}

	// A counter order started as Ready is waiting for the customer to come
	// back, so text them as staff marking it ready would. A failed listener is
	// logged and never undoes the saved order.
	if order.Status == models.Ready {
		err := event.Dispatch(r, events.OrderStatusChanged{
			OrderID:       order.ID,
			ShopID:        order.ShopID,
			Code:          order.Code,
			CustomerPhone: order.CustomerPhone,
			From:          models.Pending,
			To:            models.Ready,
		})
		if err != nil {
			slog.ErrorContext(r, "Order status listeners failed.", "order", order.ID, "error", err)
		}
	}

	inertia.Flash(r, "toast", "Counter order "+order.Code+" saved.")

	if order.Status == models.Pending {
		return web.RedirectRoute("dashboard")
	}

	return web.RedirectRoute("shoporders.show", "order", order.ID)
}

func toRequest(form StoreCounterOrder) actions.CounterOrderRequest {
	items := make([]actions.ItemRequest, len(form.Items))
	for i, item := range form.Items {
		items[i] = actions.ItemRequest{
			UploadID: item.UploadID,
			Copies:   item.Copies,
			Color:    item.ColorMode,
			Sides:    item.Sides,
			Binding:  item.Binding,
		}
	}

	services := make([]actions.ServiceRequest, len(form.Services))
	for i, service := range form.Services {
		services[i] = actions.ServiceRequest{ServiceID: service.ServiceID, Quantity: service.Quantity}
	}

	return actions.CounterOrderRequest{
		CustomerName:  form.CustomerName,
		CustomerPhone: form.CustomerPhone,
		PaperSize:     form.PaperSize,
		Note:          form.Note,
		Items:         items,
		Services:      services,
		Status:        form.Status,
		PaidNow:       form.PaidNow,
		Student:       form.Student,
	}
}

func staffShop(r *web.Request) (models.Shop, error) {
	user := models.CurrentUser(r)
	if user.ShopID == nil {
		return models.Shop{}, &web.Error{Status: http.StatusForbidden, Message: "Your account isn't linked to a shop yet."}
	}

	return model.Find[models.Shop](r, *user.ShopID)
}
