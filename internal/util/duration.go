// Package util calculates the duration of the Russo-Ukrainian war.
package util

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // embedded time zone data: Lambda may not have it
)

// Kyiv is the time zone in which calendar days are counted.
var Kyiv = mustLoadLocation("Europe/Kyiv")

var (
	// WarStart is the start of the Russo-Ukrainian war.
	WarStart = time.Date(2014, time.February, 20, 0, 0, 0, 0, Kyiv)
	// InvasionStart is the start of the full-scale invasion.
	InvasionStart = time.Date(2022, time.February, 24, 0, 0, 0, 0, Kyiv)
)

// Duration is a calendar duration in years, months and days.
type Duration struct {
	Years, Months, Days int
}

// Between returns the calendar difference between from and to (from <= to).
// The time of day is ignored; dates are taken in the Kyiv time zone.
func Between(from, to time.Time) Duration {
	fy, fm, fd := from.In(Kyiv).Date()
	ty, tm, td := to.In(Kyiv).Date()

	years := ty - fy
	months := int(tm) - int(fm)
	days := td - fd

	if days < 0 {
		months--
		// Days to the end of the previous month plus days of the current one. If the
		// previous month is shorter than the start day (31.01 → February), count from its end.
		prevMonthDays := time.Date(ty, tm, 0, 0, 0, 0, 0, time.UTC).Day()
		days = max(prevMonthDays-fd, 0) + td
	}
	if months < 0 {
		years--
		months += 12
	}

	return Duration{Years: years, Months: months, Days: days}
}

// Lasted returns how long something has lasted from from to to, both days included,
// so it matches DayNumber: on the 15th day it has lasted 15 days.
func Lasted(from, to time.Time) Duration {
	y, m, d := to.In(Kyiv).Date()
	return Between(from, time.Date(y, m, d+1, 12, 0, 0, 0, Kyiv))
}

// String formats the duration in Ukrainian, e.g. "4 роки, 11 місяців, 4 дні".
// Zero components are omitted.
func (d Duration) String() string {
	var parts []string
	if d.Years > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", d.Years, plural(d.Years, "рік", "роки", "років")))
	}
	if d.Months > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", d.Months, plural(d.Months, "місяць", "місяці", "місяців")))
	}
	if d.Days > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%d %s", d.Days, plural(d.Days, "день", "дні", "днів")))
	}
	return strings.Join(parts, ", ")
}

// English formats the duration in English, e.g. "4 years, 11 months, 4 days".
// Zero components are omitted.
func (d Duration) English() string {
	var parts []string
	if d.Years > 0 {
		parts = append(parts, englishCount(d.Years, "year"))
	}
	if d.Months > 0 {
		parts = append(parts, englishCount(d.Months, "month"))
	}
	if d.Days > 0 || len(parts) == 0 {
		parts = append(parts, englishCount(d.Days, "day"))
	}
	return strings.Join(parts, ", ")
}

// DaysEnglish formats a number of days in English: "1 day", "1763 days".
func DaysEnglish(n int) string {
	return englishCount(n, "day")
}

// OrdinalEnglish returns the English ordinal number: "1st", "2nd", "13th", "1763rd".
func OrdinalEnglish(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}

func englishCount(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return fmt.Sprintf("%d %s", n, word)
}

// DayNumber returns which day, counted in Kyiv time, the date to is since from.
// The from date itself is day 1.
func DayNumber(from, to time.Time) int {
	fy, fm, fd := from.In(Kyiv).Date()
	ty, tm, td := to.In(Kyiv).Date()
	// Count in UTC so DST switches do not shift the number of days.
	start := time.Date(fy, fm, fd, 0, 0, 0, 0, time.UTC)
	end := time.Date(ty, tm, td, 0, 0, 0, 0, time.UTC)
	return int(end.Sub(start)/(24*time.Hour)) + 1
}

// Days formats a number of days in Ukrainian: "1 день", "1762 дні", "4688 днів".
func Days(n int) string {
	return fmt.Sprintf("%d %s", n, plural(n, "день", "дні", "днів"))
}

// plural picks the word form for n according to Ukrainian grammar.
func plural(n int, one, few, many string) string {
	n %= 100
	if n >= 11 && n <= 14 {
		return many
	}
	switch n % 10 {
	case 1:
		return one
	case 2, 3, 4:
		return few
	default:
		return many
	}
}

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}
