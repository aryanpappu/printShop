package nepalidate_test

import (
	"errors"
	"testing"
	"time"

	"app/support/nepalidate"
)

// Published reference dates: BS new years as announced in Nepal, and two
// festival days fixed in the calendar.
var references = []struct {
	bs string
	ad string
}{
	{"2068-01-01", "2011-04-14"},
	{"2070-01-01", "2013-04-14"},
	{"2073-01-01", "2016-04-13"},
	{"2075-01-01", "2018-04-14"},
	{"2077-01-01", "2020-04-13"},
	{"2078-01-01", "2021-04-14"},
	{"2079-01-01", "2022-04-14"},
	{"2080-01-01", "2023-04-14"},
	{"2081-01-01", "2024-04-13"},
	{"2082-01-01", "2025-04-14"},
	{"2083-01-01", "2026-04-14"},
	{"2085-01-01", "2028-04-14"},
	// Laxmi Puja 2080 (Kartik 26) and Vijaya Dashami 2081 (Ashwin 26).
	{"2080-07-26", "2023-11-12"},
	{"2081-06-26", "2024-10-12"},
}

func TestReferenceDatesConvertBothWays(t *testing.T) {
	for _, ref := range references {
		ad, err := time.Parse(time.DateOnly, ref.ad)
		if err != nil {
			t.Fatal(err)
		}

		bs, err := nepalidate.FromAD(ad)
		if err != nil || bs.String() != ref.bs {
			t.Errorf("FromAD(%s) = %s, %v; want %s", ref.ad, bs, err, ref.bs)
		}

		parsed, err := nepalidate.Parse(ref.bs)
		if err != nil {
			t.Fatalf("Parse(%s): %v", ref.bs, err)
		}
		back, err := parsed.AD()
		if err != nil || back.Format(time.DateOnly) != ref.ad {
			t.Errorf("AD(%s) = %s, %v; want %s", ref.bs, back.Format(time.DateOnly), err, ref.ad)
		}
	}
}

func TestEveryDayInTheTableRoundTrips(t *testing.T) {
	day := time.Date(2011, time.April, 14, 0, 0, 0, 0, time.UTC)
	previous := nepalidate.Date{}
	for {
		bs, err := nepalidate.FromAD(day)
		if errors.Is(err, nepalidate.ErrOutOfRange) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		back, err := bs.AD()
		if err != nil || !back.Equal(day) {
			t.Fatalf("%s → %s → %s (%v)", day.Format(time.DateOnly), bs, back.Format(time.DateOnly), err)
		}
		if previous.Year != 0 && !(bs.Day == previous.Day+1 || bs.Day == 1) {
			t.Fatalf("%s follows %s", bs, previous)
		}
		previous = bs
		day = day.AddDate(0, 0, 1)
	}

	if previous.String() != "2100-12-31" {
		t.Errorf("the table ends at %s, want 2100-12-31", previous)
	}
}

func TestDatesOutsideTheTableAreRefused(t *testing.T) {
	if _, err := nepalidate.FromAD(time.Date(2011, time.April, 13, 0, 0, 0, 0, time.UTC)); !errors.Is(err, nepalidate.ErrOutOfRange) {
		t.Errorf("the day before BS 2068 gave %v", err)
	}
	if _, err := (nepalidate.Date{Year: 2101, Month: 1, Day: 1}).AD(); !errors.Is(err, nepalidate.ErrOutOfRange) {
		t.Errorf("BS 2101 gave %v", err)
	}
	for _, bad := range []string{"2083-13-01", "2083-01-32", "2083-01-00", "2083-1-1", "nonsense"} {
		if _, err := nepalidate.Parse(bad); err == nil {
			t.Errorf("Parse(%q) was accepted", bad)
		}
	}
}

func TestFiscalYearsStartOnShrawanFirst(t *testing.T) {
	cases := map[string]string{
		"2083-03-31": "2082/83",
		"2083-04-01": "2083/84",
		"2083-08-25": "2083/84",
		"2099-04-01": "2099/00",
	}
	for bs, want := range cases {
		d, err := nepalidate.Parse(bs)
		if err != nil {
			t.Fatal(err)
		}
		if got := nepalidate.FiscalYear(d); got != want {
			t.Errorf("FiscalYear(%s) = %s, want %s", bs, got, want)
		}
	}
}

func TestMonthRangeAndLongFormat(t *testing.T) {
	from, to, err := nepalidate.MonthRange(2083, 8)
	if err != nil {
		t.Fatal(err)
	}
	if from.Format(time.DateOnly) != "2026-11-17" || to.Format(time.DateOnly) != "2026-12-15" {
		t.Errorf("Mangsir 2083 = %s to %s", from.Format(time.DateOnly), to.Format(time.DateOnly))
	}

	d, _ := nepalidate.FromAD(time.Date(2026, time.December, 11, 0, 0, 0, 0, time.UTC))
	if d.Long() != "25 Mangsir 2083" {
		t.Errorf("Long() = %q", d.Long())
	}
}
