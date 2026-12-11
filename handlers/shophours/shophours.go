// Package shophours lets a shop's owner set the weekly opening hours, dated
// closures (Dashain, Tihar), a map link and the price of passport-size photo
// sheets. The settings page loads and saves them as JSON (see
// resources/js/components/settings/HoursSettings.tsx).
package shophours

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/hours"
)

// DayHours is one weekday in the settings form.
type DayHours struct {
	Weekday int64  `json:"weekday"`
	Open    bool   `json:"open"`
	Opens   string `json:"opens"`
	Closes  string `json:"closes"`
}

// ClosureRow is a closure as the settings form lists it.
type ClosureRow struct {
	ID       int64  `json:"id"`
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
	Note     string `json:"note"`
}

// State is everything the hours settings card shows.
type State struct {
	Days       []DayHours   `json:"days"`
	Closures   []ClosureRow `json:"closures"`
	MapURL     string       `json:"map_url"`
	PPSetPaisa *int64       `json:"pp_set_paisa"`
	Status     hours.Status `json:"status"`
}

// Show returns the owner's current hours settings.
func Show(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageShopSettings)
	if err != nil {
		return web.Fail(err)
	}

	return respond(r, shop)
}

type UpdateHours struct {
	Days   []DayHours `json:"days"`
	MapURL string     `json:"map_url"`
}

func (f *UpdateHours) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Days, rule.Required, rule.Min(7), rule.Max(7)),
		rule.Field(&f.MapURL, rule.Max(500)).Label("map link"),
	)
}

// Update replaces the weekly hours and the map link.
func Update(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageShopSettings)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateHours]()
	if err != nil {
		return web.Fail(err)
	}

	mapURL := strings.TrimSpace(form.MapURL)
	if mapURL != "" && !IsMapLink(mapURL) {
		return web.Invalid("map_url", "Paste a Google Maps link to your shop, starting with https://maps.app.goo.gl/ or https://www.google.com/maps/.")
	}

	rows := []models.ShopHour{}
	seen := map[int64]bool{}
	for i, day := range form.Days {
		if day.Weekday < 0 || day.Weekday > 6 || seen[day.Weekday] {
			return web.Invalid(fmt.Sprintf("days.%d", i), "Give each day of the week once.")
		}
		seen[day.Weekday] = true
		if !day.Open {
			continue
		}
		opens, okOpens := hours.ParseClock(day.Opens)
		closes, okCloses := hours.ParseClock(day.Closes)
		if !okOpens || opens >= 24*60 {
			return web.Invalid(fmt.Sprintf("days.%d.opens", i), "Enter an opening time such as 09:00.")
		}
		if !okCloses {
			return web.Invalid(fmt.Sprintf("days.%d.closes", i), "Enter a closing time such as 19:00.")
		}
		if closes <= opens {
			return web.Invalid(fmt.Sprintf("days.%d.closes", i), "The closing time must be after the opening time.")
		}
		rows = append(rows, models.ShopHour{ShopID: shop.ID, Weekday: day.Weekday, OpensMinute: int64(opens), ClosesMinute: int64(closes)})
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.ShopHour]().WhereEq("shop_id", shop.ID).Delete(ctx); err != nil {
			return err
		}
		if len(rows) > 0 {
			if err := model.CreateMany(ctx, rows); err != nil {
				return err
			}
		}
		var link *string
		if mapURL != "" {
			link = &mapURL
		}

		return model.Update(ctx, &shop, db.Values{"map_url": link})
	})
	if err != nil {
		return web.Fail(err)
	}

	return respond(r, shop)
}

type NewClosure struct {
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
	Note     string `json:"note"`
}

func (f *NewClosure) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsOn, rule.Required, rule.DateFormat(hours.DateLayout)).Label("first day"),
		rule.Field(&f.EndsOn, rule.Required, rule.DateFormat(hours.DateLayout)).Label("last day"),
		rule.Field(&f.Note, rule.Max(100)).Label("note"),
	)
}

// MaxClosures is how many closures a shop may have ahead of it.
const MaxClosures = 30

// StoreClosure adds a run of days the shop is closed.
func StoreClosure(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageShopSettings)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewClosure]()
	if err != nil {
		return web.Fail(err)
	}

	from, _ := time.Parse(hours.DateLayout, form.StartsOn)
	to, _ := time.Parse(hours.DateLayout, form.EndsOn)
	today, _ := time.Parse(hours.DateLayout, date.Now(r).In(hours.Nepal).Format(hours.DateLayout))
	switch {
	case to.Before(from):
		return web.Invalid("ends_on", "The last day can't be before the first day.")
	case to.Before(today):
		return web.Invalid("ends_on", "This closure is already over.")
	case to.Sub(from) > 90*24*time.Hour:
		return web.Invalid("ends_on", "A closure can be at most 90 days long.")
	case from.After(today.AddDate(2, 0, 0)):
		return web.Invalid("starts_on", "Add closures up to two years ahead.")
	}

	ahead, err := model.Query[models.ShopClosure]().WhereEq("shop_id", shop.ID).WhereGe("ends_on", today.Format(hours.DateLayout)).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if ahead >= MaxClosures {
		return web.Invalid("starts_on", fmt.Sprintf("You can plan at most %d closures. Remove one first.", MaxClosures))
	}

	closure := models.ShopClosure{ShopID: shop.ID, StartsOn: from, EndsOn: to, Note: strings.TrimSpace(form.Note)}
	if err := model.Create(r, &closure); err != nil {
		return web.Fail(err)
	}

	return respond(r, shop)
}

// DestroyClosure removes one of the shop's closures.
func DestroyClosure(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageShopSettings)
	if err != nil {
		return web.Fail(err)
	}

	closure, err := model.Query[models.ShopClosure]().WhereEq("shop_id", shop.ID).FromRoute(r, "closure")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &closure); err != nil {
		return web.Fail(err)
	}

	return respond(r, shop)
}

type PhotoSetPrice struct {
	// PPSetPaisa is the price of eight passport-size photos; null stops
	// offering them.
	PPSetPaisa *int64 `json:"pp_set_paisa"`
}

func (f *PhotoSetPrice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PPSetPaisa, rule.Between[int64](0, 1_000_000)).Label("price"),
	)
}

// UpdatePhotoSet sets the price of passport-size photo sheets.
func UpdatePhotoSet(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageShopSettings)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PhotoSetPrice]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &shop, db.Values{"pp_set_paisa": form.PPSetPaisa}); err != nil {
		return web.Fail(err)
	}

	return respond(r, shop)
}

func respond(r *web.Request, shop models.Shop) *web.Response {
	shop, err := model.Find[models.Shop](r, shop.ID)
	if err != nil {
		return web.Fail(err)
	}
	schedule, err := models.ShopSchedule(r, shop.ID)
	if err != nil {
		return web.Fail(err)
	}
	closures, err := model.Query[models.ShopClosure]().
		WhereEq("shop_id", shop.ID).
		WhereGe("ends_on", date.Now(r).In(hours.Nepal).Format(hours.DateLayout)).
		OrderBy("starts_on").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	state := State{Days: []DayHours{}, Closures: []ClosureRow{}, PPSetPaisa: shop.PPSetPaisa, Status: schedule.At(date.Now(r))}
	if shop.MapURL != nil {
		state.MapURL = *shop.MapURL
	}
	for weekday := range int64(7) {
		day := DayHours{Weekday: weekday, Opens: "09:00", Closes: "19:00"}
		for _, d := range schedule.Days {
			if int64(d.Weekday) == weekday {
				day = DayHours{Weekday: weekday, Open: true, Opens: hours.Clock(d.Opens), Closes: hours.Clock(d.Closes)}
			}
		}
		state.Days = append(state.Days, day)
	}
	for _, c := range closures {
		state.Closures = append(state.Closures, ClosureRow{
			ID: c.ID, StartsOn: c.StartsOn.Format(hours.DateLayout), EndsOn: c.EndsOn.Format(hours.DateLayout), Note: c.Note,
		})
	}

	return web.JSON(state).WithHeader("Cache-Control", "no-store")
}

// IsMapLink reports whether link is an https Google Maps link: on
// maps.google.com, maps.app.goo.gl, goo.gl/maps or google.com/maps.
func IsMapLink(link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Opaque != "" {
		return false
	}

	host := strings.ToLower(u.Hostname())
	path := u.EscapedPath()
	switch host {
	case "maps.google.com", "maps.app.goo.gl":
		return true
	case "goo.gl":
		return path == "/maps" || strings.HasPrefix(path, "/maps/")
	case "google.com", "www.google.com":
		return path == "/maps" || strings.HasPrefix(path, "/maps/")
	default:
		return false
	}
}
