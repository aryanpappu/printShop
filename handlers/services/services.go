// Package services is the owner's catalogue of jobs besides printing a
// customer's file, such as lamination or a photocopy of a paper.
package services

import (
	"net/http"
	"strings"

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

// MaxServices keeps a shop's catalogue to a size the counter form can show.
const MaxServices = 100

type SaveService struct {
	Name       string             `json:"name"`
	Unit       models.ServiceUnit `json:"unit"`
	PricePaisa int64              `json:"price_paisa"`
	Active     bool               `json:"active"`
	SortOrder  int64              `json:"sort_order"`
}

func (f *SaveService) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Unit, rule.Required, rule.In(models.ServiceUnits...)),
		rule.Field(&f.PricePaisa, rule.Between[int64](0, models.MaxServicePrice)),
		rule.Field(&f.SortOrder, rule.Between[int64](0, 100_000)),
	)
}

// Index lists the shop's services in the order the counter form shows them.
func Index(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	services, err := model.Query[models.Service]().
		WhereEq("shop_id", shop.ID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Staff/Services", inertia.Props{
		"shop":     shop,
		"services": services,
		"units":    models.ServiceUnits,
	})
}

func Store(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveService]()
	if err != nil {
		return web.Fail(err)
	}

	count, err := model.Query[models.Service]().WhereEq("shop_id", shop.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if count >= MaxServices {
		return web.Invalid("name", "A shop can have up to 100 services. Switch off or delete one you no longer offer.")
	}

	service := models.Service{
		ShopID:     shop.ID,
		Name:       strings.TrimSpace(form.Name),
		Unit:       form.Unit,
		PricePaisa: form.PricePaisa,
		Active:     form.Active,
		SortOrder:  form.SortOrder,
	}
	if err := model.Create(r, &service); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action: audit.ServiceCreated, SubjectType: "service", SubjectID: audit.ID(service.ID),
		Details: map[string]any{"name": service.Name, "unit": string(service.Unit), "price_paisa": service.PricePaisa, "active": service.Active},
	})
	inertia.Flash(r, "toast", service.Name+" added.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	service, err := find(r, shop)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveService]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &service, db.Values{
		"name":        strings.TrimSpace(form.Name),
		"unit":        form.Unit,
		"price_paisa": form.PricePaisa,
		"active":      form.Active,
		"sort_order":  form.SortOrder,
	})
	if err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action: audit.ServiceUpdated, SubjectType: "service", SubjectID: audit.ID(service.ID),
		Details: map[string]any{"name": service.Name, "unit": string(service.Unit), "price_paisa": service.PricePaisa, "active": service.Active},
	})
	inertia.Flash(r, "toast", service.Name+" saved.")

	return web.Back()
}

// Destroy deletes a service. Orders that used it keep their copy of its name
// and price.
func Destroy(r *web.Request) *web.Response {
	shop, err := ownShop(r)
	if err != nil {
		return web.Fail(err)
	}

	service, err := find(r, shop)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &service); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action: audit.ServiceDeleted, SubjectType: "service", SubjectID: audit.ID(service.ID),
		Details: map[string]any{"name": service.Name},
	})
	inertia.Flash(r, "toast", service.Name+" deleted.")

	return web.Back()
}

// find loads a service from the route, only from the owner's own shop, so
// another shop's service looks like it doesn't exist.
func find(r *web.Request, shop models.Shop) (models.Service, error) {
	return model.Query[models.Service]().WhereEq("shop_id", shop.ID).FromRoute(r, "service")
}

func ownShop(r *web.Request) (models.Shop, error) {
	user := models.CurrentUser(r)
	if user.ShopID == nil {
		return models.Shop{}, &web.Error{Status: http.StatusForbidden, Message: "Your account isn't linked to a shop yet."}
	}

	if err := auth.Authorize(r, models.ManageServices(*user.ShopID)); err != nil {
		return models.Shop{}, err
	}

	return model.Find[models.Shop](r, *user.ShopID)
}
