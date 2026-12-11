// Package nepalidate converts dates between the Gregorian calendar (AD) and
// Bikram Sambat (BS), the calendar Nepali shops, bills and offices use.
//
// BS months don't follow a formula: their lengths are set each year from the
// panchang. The table below holds the month lengths for BS 2068 to 2100
// (AD 2011 to 2044). Years up to 2083 are published calendars; later years
// are the projections every converter uses and may move by a day when the
// official calendar for that year comes out. resources/js/lib/nepaliDate.ts
// holds the same table, so keep the two in step.
package nepalidate

import (
	"errors"
	"fmt"
	"time"
)

// MinYear and MaxYear are the BS years the table covers.
const (
	MinYear = 2068
	MaxYear = 2100
)

// ErrOutOfRange means a date falls outside the years the table covers.
var ErrOutOfRange = errors.New("nepalidate: date outside BS 2068 to 2100")

// ErrInvalid means a BS date doesn't exist, such as the 32nd of a 31-day month.
var ErrInvalid = errors.New("nepalidate: no such BS date")

// epoch is AD 2011-04-14, the day BS 2068-01-01 began.
var epoch = time.Date(2011, time.April, 14, 0, 0, 0, 0, time.UTC)

// monthDays[y-MinYear] are the lengths of BS year y's twelve months, from
// Baisakh to Chaitra.
var monthDays = [MaxYear - MinYear + 1][12]int{
	{31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30}, // 2068
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31}, // 2069
	{31, 31, 31, 32, 31, 31, 29, 30, 30, 29, 30, 30}, // 2070
	{31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30}, // 2071
	{31, 32, 31, 32, 31, 30, 30, 29, 30, 29, 30, 30}, // 2072
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31}, // 2073
	{31, 31, 31, 32, 31, 31, 30, 29, 30, 29, 30, 30}, // 2074
	{31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30}, // 2075
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 30}, // 2076
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 30, 29, 31}, // 2077
	{31, 31, 31, 32, 31, 31, 30, 29, 30, 29, 30, 30}, // 2078
	{31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30}, // 2079
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 30}, // 2080
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 30, 29, 31}, // 2081
	{31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30}, // 2082
	{31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30}, // 2083
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31}, // 2084
	{30, 32, 31, 32, 31, 30, 30, 30, 29, 30, 29, 31}, // 2085
	{31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30}, // 2086
	{31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30}, // 2087
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31}, // 2088
	{30, 32, 31, 32, 31, 30, 30, 30, 29, 30, 29, 31}, // 2089
	{31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30}, // 2090
	{31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30}, // 2091
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31}, // 2092
	{31, 31, 31, 32, 31, 31, 29, 30, 30, 29, 29, 31}, // 2093
	{31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30}, // 2094
	{31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30}, // 2095
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31}, // 2096
	{31, 31, 31, 32, 31, 31, 29, 30, 30, 29, 30, 30}, // 2097
	{31, 31, 32, 31, 31, 31, 30, 29, 30, 29, 30, 30}, // 2098
	{31, 31, 32, 32, 31, 30, 30, 29, 30, 29, 30, 30}, // 2099
	{31, 32, 31, 32, 31, 30, 30, 30, 29, 29, 30, 31}, // 2100
}

// MonthNames are the BS months in English, as shops write them on bills.
var MonthNames = [12]string{
	"Baisakh", "Jestha", "Asar", "Shrawan", "Bhadra", "Ashwin",
	"Kartik", "Mangsir", "Poush", "Magh", "Falgun", "Chaitra",
}

// MonthNamesNepali are the same months in Nepali.
var MonthNamesNepali = [12]string{
	"बैशाख", "जेठ", "असार", "साउन", "भदौ", "असोज",
	"कार्तिक", "मंसिर", "पुष", "माघ", "फागुन", "चैत",
}

// Date is a day in Bikram Sambat. Month runs from 1 (Baisakh) to 12
// (Chaitra).
type Date struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

// DaysInMonth is how many days BS month m of year y has.
func DaysInMonth(y, m int) (int, error) {
	if y < MinYear || y > MaxYear {
		return 0, ErrOutOfRange
	}
	if m < 1 || m > 12 {
		return 0, ErrInvalid
	}

	return monthDays[y-MinYear][m-1], nil
}

func yearDays(y int) int {
	total := 0
	for _, days := range monthDays[y-MinYear] {
		total += days
	}

	return total
}

// FromAD converts the calendar day of t (its year, month and day as written,
// whatever its location) to BS. Convert t to Nepal time first when it is an
// instant rather than a day.
func FromAD(t time.Time) (Date, error) {
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	offset := int(day.Sub(epoch).Hours() / 24)
	if offset < 0 {
		return Date{}, ErrOutOfRange
	}

	for y := MinYear; y <= MaxYear; y++ {
		for m, days := range monthDays[y-MinYear] {
			if offset < days {
				return Date{Year: y, Month: m + 1, Day: offset + 1}, nil
			}
			offset -= days
		}
	}

	return Date{}, ErrOutOfRange
}

// AD is the Gregorian day d falls on, at midnight UTC.
func (d Date) AD() (time.Time, error) {
	if err := d.Validate(); err != nil {
		return time.Time{}, err
	}

	offset := 0
	for y := MinYear; y < d.Year; y++ {
		offset += yearDays(y)
	}
	for m := 1; m < d.Month; m++ {
		offset += monthDays[d.Year-MinYear][m-1]
	}
	offset += d.Day - 1

	return epoch.AddDate(0, 0, offset), nil
}

// Validate reports whether d is a real day within the table.
func (d Date) Validate() error {
	days, err := DaysInMonth(d.Year, d.Month)
	if err != nil {
		return err
	}
	if d.Day < 1 || d.Day > days {
		return ErrInvalid
	}

	return nil
}

// String writes d as 2083-08-25.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// Long writes d as 25 Mangsir 2083.
func (d Date) Long() string {
	if d.Month < 1 || d.Month > 12 {
		return d.String()
	}

	return fmt.Sprintf("%d %s %d", d.Day, MonthNames[d.Month-1], d.Year)
}

// Parse reads a BS date written as YYYY-MM-DD.
func Parse(s string) (Date, error) {
	var d Date
	if _, err := fmt.Sscanf(s, "%4d-%2d-%2d", &d.Year, &d.Month, &d.Day); err != nil || len(s) != 10 {
		return Date{}, ErrInvalid
	}

	return d, d.Validate()
}

// FiscalYear is Nepal's fiscal year d falls in, which runs from 1 Shrawan to
// the end of Asar, written as 2083/84.
func FiscalYear(d Date) string {
	start := d.Year
	if d.Month < 4 {
		start--
	}

	return fmt.Sprintf("%d/%02d", start, (start+1)%100)
}

// MonthRange is the first and last AD day of BS month m of year y.
func MonthRange(y, m int) (time.Time, time.Time, error) {
	days, err := DaysInMonth(y, m)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	first, err := Date{Year: y, Month: m, Day: 1}.AD()
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	return first, first.AddDate(0, 0, days-1), nil
}
