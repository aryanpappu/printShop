package hours_test

import (
	"testing"
	"time"

	"app/support/hours"
)

// Sunday to Friday 9:00 to 19:00, closed on Saturday.
var week = hours.Schedule{Days: []hours.Day{
	{Weekday: time.Sunday, Opens: 540, Closes: 1140},
	{Weekday: time.Monday, Opens: 540, Closes: 1140},
	{Weekday: time.Tuesday, Opens: 540, Closes: 1140},
	{Weekday: time.Wednesday, Opens: 540, Closes: 1140},
	{Weekday: time.Thursday, Opens: 540, Closes: 1140},
	{Weekday: time.Friday, Opens: 540, Closes: 1140},
}}

func nepal(value string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", value, hours.Nepal)
	if err != nil {
		panic(err)
	}

	return t
}

func TestOpenDuringHours(t *testing.T) {
	// 2026-12-14 is a Monday.
	status := week.At(nepal("2026-12-14 10:30"))
	if !status.Configured || !status.OpenNow || status.ClosesAt != "19:00" || status.NextOpen != nil {
		t.Errorf("status = %+v, want open until 19:00", status)
	}
}

func TestClosedInTheEveningOpensTomorrow(t *testing.T) {
	status := week.At(nepal("2026-12-14 19:00"))
	if status.OpenNow || status.NextOpen == nil || status.NextOpen.InDays != 1 || status.NextOpen.Weekday != "Tuesday" || status.NextOpen.Time != "09:00" {
		t.Errorf("status = %+v, want closed until Tuesday 09:00", status)
	}
}

func TestEarlyMorningOpensLaterToday(t *testing.T) {
	status := week.At(nepal("2026-12-14 07:15"))
	if status.OpenNow || status.NextOpen == nil || status.NextOpen.InDays != 0 {
		t.Errorf("status = %+v, want opening later today", status)
	}
}

func TestSaturdayOpensOnSunday(t *testing.T) {
	// 2026-12-12 is a Saturday.
	status := week.At(nepal("2026-12-12 11:00"))
	if status.OpenNow || status.NextOpen == nil || status.NextOpen.Weekday != "Sunday" || status.NextOpen.Date != "2026-12-13" {
		t.Errorf("status = %+v, want closed until Sunday", status)
	}
}

func TestTheClockIsNepalTime(t *testing.T) {
	// 04:00 UTC is 09:45 in Kathmandu.
	status := week.At(time.Date(2026, 12, 14, 4, 0, 0, 0, time.UTC))
	if !status.OpenNow {
		t.Errorf("status = %+v, want open at 09:45 Nepal time", status)
	}
}

func TestAClosureSkipsItsDays(t *testing.T) {
	schedule := week
	schedule.Closures = []hours.Closure{{From: "2026-12-14", To: "2026-12-17", Note: "Tihar"}}

	status := schedule.At(nepal("2026-12-15 10:00"))
	if status.OpenNow || status.Closure == nil || status.Closure.Note != "Tihar" {
		t.Fatalf("status = %+v, want closed for Tihar", status)
	}
	if status.NextOpen == nil || status.NextOpen.Date != "2026-12-18" || status.NextOpen.InDays != 3 {
		t.Errorf("next open = %+v, want Friday 18 December", status.NextOpen)
	}
}

func TestNoHoursSaysNothing(t *testing.T) {
	if status := (hours.Schedule{}).At(time.Now()); status.Configured {
		t.Errorf("status = %+v, want unconfigured", status)
	}
}

func TestWeekStartsOnSunday(t *testing.T) {
	days := week.Week()
	if len(days) != 7 || days[0].Weekday != "Sunday" || days[0].Opens != "09:00" || !days[6].Closed {
		t.Errorf("week = %+v", days)
	}
}

func TestClock(t *testing.T) {
	for value, minutes := range map[string]int{"00:00": 0, "09:30": 570, "24:00": 1440, "23:59": 1439} {
		if got, ok := hours.ParseClock(value); !ok || got != minutes {
			t.Errorf("ParseClock(%q) = %d, %t", value, got, ok)
		}
		if hours.Clock(minutes) != value {
			t.Errorf("Clock(%d) = %q", minutes, hours.Clock(minutes))
		}
	}
	for _, bad := range []string{"9:30", "24:01", "12:60", "ab:cd", "", "12-30"} {
		if _, ok := hours.ParseClock(bad); ok {
			t.Errorf("ParseClock(%q) was accepted", bad)
		}
	}
}
