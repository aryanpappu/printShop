// Package hours works out whether a shop is open from its weekly opening
// hours and dated closures (such as Dashain), and when it opens next. Shops
// trade in Nepal time, which has no daylight saving.
package hours

import (
	"fmt"
	"time"
)

// Nepal is Asia/Kathmandu, or its fixed +05:45 offset when the system has
// no time zone data.
var Nepal = func() *time.Location {
	if loc, err := time.LoadLocation("Asia/Kathmandu"); err == nil {
		return loc
	}

	return time.FixedZone("NPT", 5*3600+45*60)
}()

// DateLayout is how closure dates are written.
const DateLayout = "2006-01-02"

// Day is one open weekday, in minutes after midnight (Closes may be 1440).
type Day struct {
	Weekday time.Weekday
	Opens   int
	Closes  int
}

// Closure is a run of days the shop is closed, both dates included.
type Closure struct {
	From string `json:"from"`
	To   string `json:"to"`
	Note string `json:"note"`
}

// Schedule is a shop's opening hours.
type Schedule struct {
	Days     []Day
	Closures []Closure
}

// Opening is when the shop next opens.
type Opening struct {
	Date    string `json:"date"`
	Weekday string `json:"weekday"`
	Time    string `json:"time"`
	// InDays is 0 for later today, 1 for tomorrow, and so on.
	InDays int `json:"in_days"`
}

// Status is what the order page says about the shop right now.
type Status struct {
	// Configured is false when the owner hasn't set any opening hours, so
	// the pages say nothing about them.
	Configured bool   `json:"configured"`
	OpenNow    bool   `json:"open_now"`
	ClosesAt   string `json:"closes_at,omitempty"`
	// NextOpen is nil while open, or when no opening is set in the next
	// year.
	NextOpen *Opening `json:"next_open"`
	// Closure is the closure the shop is in today, if any.
	Closure *Closure `json:"closure"`
}

// WeekDay is one row of the weekly hours a customer sees.
type WeekDay struct {
	Weekday string `json:"weekday"`
	Opens   string `json:"opens,omitempty"`
	Closes  string `json:"closes,omitempty"`
	Closed  bool   `json:"closed"`
}

// Configured reports whether any weekday has hours.
func (s Schedule) Configured() bool { return len(s.Days) > 0 }

func (s Schedule) day(weekday time.Weekday) (Day, bool) {
	for _, d := range s.Days {
		if d.Weekday == weekday {
			return d, true
		}
	}

	return Day{}, false
}

func (s Schedule) closure(date string) *Closure {
	for _, c := range s.Closures {
		if c.From <= date && date <= c.To {
			return &c
		}
	}

	return nil
}

// At says whether the shop is open at now, and if not, when it opens next.
func (s Schedule) At(now time.Time) Status {
	if !s.Configured() {
		return Status{}
	}

	local := now.In(Nepal)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, Nepal)
	minute := local.Hour()*60 + local.Minute()

	status := Status{Configured: true, Closure: s.closure(today.Format(DateLayout))}
	if status.Closure == nil {
		if d, ok := s.day(local.Weekday()); ok && d.Opens <= minute && minute < d.Closes {
			status.OpenNow = true
			status.ClosesAt = Clock(d.Closes)

			return status
		}
	}

	for offset := range 400 {
		date := today.AddDate(0, 0, offset)
		if s.closure(date.Format(DateLayout)) != nil {
			continue
		}
		d, ok := s.day(date.Weekday())
		if !ok || (offset == 0 && d.Opens <= minute) {
			continue
		}
		status.NextOpen = &Opening{
			Date:    date.Format(DateLayout),
			Weekday: date.Weekday().String(),
			Time:    Clock(d.Opens),
			InDays:  offset,
		}

		break
	}

	return status
}

// Week lists the weekly hours from Sunday, the first day of the Nepali week.
func (s Schedule) Week() []WeekDay {
	week := make([]WeekDay, 0, 7)
	for weekday := time.Sunday; weekday <= time.Saturday; weekday++ {
		row := WeekDay{Weekday: weekday.String(), Closed: true}
		if d, ok := s.day(weekday); ok {
			row = WeekDay{Weekday: weekday.String(), Opens: Clock(d.Opens), Closes: Clock(d.Closes)}
		}
		week = append(week, row)
	}

	return week
}

// Upcoming lists the closures that haven't ended by now, soonest first, at
// most limit of them.
func (s Schedule) Upcoming(now time.Time, limit int) []Closure {
	today := now.In(Nepal).Format(DateLayout)
	out := []Closure{}
	for _, c := range s.Closures {
		if c.To >= today && len(out) < limit {
			out = append(out, c)
		}
	}

	return out
}

// Clock writes minutes after midnight as "09:30"; 1440 is "24:00".
func Clock(minutes int) string {
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// ParseClock reads "09:30" (or "24:00") as minutes after midnight.
func ParseClock(value string) (int, bool) {
	var h, m int
	if len(value) != 5 || value[2] != ':' {
		return 0, false
	}
	if _, err := fmt.Sscanf(value, "%02d:%02d", &h, &m); err != nil {
		return 0, false
	}
	if h < 0 || m < 0 || m > 59 || h > 24 || (h == 24 && m != 0) {
		return 0, false
	}

	return h*60 + m, true
}
