package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/support/hours"
)

// ShopHour is one weekday a shop opens, in minutes after midnight Nepal
// time. A weekday without a row is a closed day.
type ShopHour struct {
	ID           int64     `json:"id"`
	ShopID       int64     `json:"shop_id"`
	Weekday      int64     `json:"weekday"`
	OpensMinute  int64     `json:"opens_minute"`
	ClosesMinute int64     `json:"closes_minute"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ShopClosure is a run of days a shop is closed, such as Dashain, both
// dates included.
type ShopClosure struct {
	ID        int64     `json:"id"`
	ShopID    int64     `json:"shop_id"`
	StartsOn  time.Time `json:"starts_on"`
	EndsOn    time.Time `json:"ends_on"`
	Note      string    `json:"note" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ShopSchedule loads a shop's opening hours and the closures that haven't
// ended a year or more ago.
func ShopSchedule(ctx context.Context, shopID int64) (hours.Schedule, error) {
	days, err := model.Query[ShopHour]().WhereEq("shop_id", shopID).OrderBy("weekday").Get(ctx)
	if err != nil {
		return hours.Schedule{}, err
	}

	closures, err := model.Query[ShopClosure]().
		WhereEq("shop_id", shopID).
		WhereGe("ends_on", date.Now(ctx).AddDate(-1, 0, 0).Format(hours.DateLayout)).
		OrderBy("starts_on").
		Limit(200).
		Get(ctx)
	if err != nil {
		return hours.Schedule{}, err
	}

	schedule := hours.Schedule{}
	for _, d := range days {
		schedule.Days = append(schedule.Days, hours.Day{
			Weekday: time.Weekday(d.Weekday),
			Opens:   int(d.OpensMinute),
			Closes:  int(d.ClosesMinute),
		})
	}
	for _, c := range closures {
		schedule.Closures = append(schedule.Closures, hours.Closure{
			From: c.StartsOn.Format(hours.DateLayout),
			To:   c.EndsOn.Format(hours.DateLayout),
			Note: c.Note,
		})
	}

	return schedule, nil
}
