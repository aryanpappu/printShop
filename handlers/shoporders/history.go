package shoporders

import (
	"cmp"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// PerPage is how many orders one page of the order history lists.
const PerPage = 25

// HistoryFilters is what the order history is narrowed by. Every field may be
// empty.
type HistoryFilters struct {
	Search string `json:"q"`
	Status string `json:"status"`
	From   string `json:"from"`
	To     string `json:"to"`
}

// Index lists every order the shop has taken, newest first, with search by
// code, customer name or phone, and filters by status and the day it was
// placed (in the shop's time zone).
func Index(r *web.Request) *web.Response {
	shop, err := staffShop(r)
	if err != nil {
		return web.Fail(err)
	}

	filters := readFilters(r.URL.Query())

	query := model.Query[models.Order]().WhereEq("shop_id", shop.ID)

	if filters.Search != "" {
		pattern := "%" + escapeLike(filters.Search) + "%"
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}

			return -1
		}, filters.Search)

		query = query.WhereGroup(func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			q = q.WhereLike("code", pattern, false).
				OrWhereLike("customer_name", pattern, false).
				OrWhereLike("customer_phone", pattern, false)
			// Phones are stored as typed, so "98000 00000" should still find
			// "9800000000".
			if len(digits) >= 4 {
				q = q.OrWhereRaw("regexp_replace(customer_phone, '[^0-9]', '', 'g') like ?", "%"+digits+"%")
			}

			return q
		})
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.From != "" {
		from, _ := date.Parse(filters.From)
		query = query.WhereGe("created_at", from.In(actions.ShopLocation).UTC())
	}
	if filters.To != "" {
		to, _ := date.Parse(filters.To)
		query = query.WhereLt("created_at", to.AddDays(1).In(actions.ShopLocation).UTC())
	}

	orders, err := query.Latest("created_at").Latest("id").Paginate(r, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Staff/Orders/Index", inertia.Props{
		"shop":    shop,
		"filters": filters,
		"orders": orders.Appends(url.Values{
			"q":      {filters.Search},
			"status": {filters.Status},
			"from":   {filters.From},
			"to":     {filters.To},
		}).OnEachSide(1),
		"time_zone": actions.ShopTimeZone,
	})
}

// Show is one order's full detail, with its files and the same status and
// payment actions as the queue.
func Show(r *web.Request) *web.Response {
	shop, err := staffShop(r)
	if err != nil {
		return web.Fail(err)
	}

	order, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &order, "items.upload"); err != nil {
		return web.Fail(err)
	}
	slices.SortFunc(order.Items, func(a, b models.OrderItem) int { return cmp.Compare(a.ID, b.ID) })

	return inertia.Render("Staff/Orders/Show", inertia.Props{
		"shop":      shop,
		"order":     order,
		"time_zone": actions.ShopTimeZone,
	})
}

// readFilters keeps only filters that make sense, so a hand-edited URL
// never breaks the page.
func readFilters(query url.Values) HistoryFilters {
	filters := HistoryFilters{Search: strings.TrimSpace(query.Get("q"))}
	if len([]rune(filters.Search)) > 100 {
		filters.Search = string([]rune(filters.Search)[:100])
	}

	switch status := models.OrderStatus(strings.ToUpper(query.Get("status"))); status {
	case models.Pending, models.Printing, models.Ready, models.Collected, models.Cancelled:
		filters.Status = string(status)
	}

	if d, err := date.Parse(query.Get("from")); err == nil {
		filters.From = d.String()
	}
	if d, err := date.Parse(query.Get("to")); err == nil {
		filters.To = d.String()
	}

	return filters
}

// escapeLike makes % and _ in a search match themselves.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func staffShop(r *web.Request) (models.Shop, error) {
	user := models.CurrentUser(r)
	if user.ShopID == nil {
		return models.Shop{}, &web.Error{Status: http.StatusForbidden, Message: "Your account isn't linked to a shop yet."}
	}

	return model.Find[models.Shop](r, *user.ShopID)
}
