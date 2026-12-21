package util

import (
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 0, 0, 0, Kyiv)
}

func TestBetween(t *testing.T) {
	tests := []struct {
		from, to time.Time
		want     Duration
	}{
		{date(2022, 2, 24), date(2022, 2, 24), Duration{}},
		{date(2022, 2, 24), date(2022, 2, 25), Duration{0, 0, 1}},
		{date(2022, 2, 24), date(2023, 2, 24), Duration{1, 0, 0}},
		{date(2022, 2, 24), date(2026, 12, 21), Duration{4, 9, 27}},
		{date(2014, 2, 20), date(2026, 12, 21), Duration{12, 10, 1}},
		{date(2022, 2, 24), date(2027, 1, 28), Duration{4, 11, 4}},
		{date(2022, 2, 24), date(2022, 3, 23), Duration{0, 0, 27}},
		{date(2022, 1, 31), date(2022, 3, 1), Duration{0, 1, 1}},
	}
	for _, tt := range tests {
		if got := Between(tt.from, tt.to); got != tt.want {
			t.Errorf("Between(%s, %s) = %+v, want %+v",
				tt.from.Format(time.DateOnly), tt.to.Format(time.DateOnly), got, tt.want)
		}
	}
}

func TestBetweenUsesKyivDate(t *testing.T) {
	// 23:30 UTC on 23.02.2023 is already 24.02.2023 in Kyiv.
	now := time.Date(2023, 2, 23, 23, 30, 0, 0, time.UTC)
	if got, want := Between(InvasionStart, now), (Duration{1, 0, 0}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDurationString(t *testing.T) {
	tests := []struct {
		d    Duration
		want string
	}{
		{Duration{4, 11, 4}, "4 роки, 11 місяців, 4 дні"},
		{Duration{1, 1, 1}, "1 рік, 1 місяць, 1 день"},
		{Duration{5, 2, 21}, "5 років, 2 місяці, 21 день"},
		{Duration{12, 0, 0}, "12 років"},
		{Duration{21, 0, 11}, "21 рік, 11 днів"},
		{Duration{0, 0, 0}, "0 днів"},
	}
	for _, tt := range tests {
		if got := tt.d.String(); got != tt.want {
			t.Errorf("%+v.String() = %q, want %q", tt.d, got, tt.want)
		}
	}
}

func TestDayNumber(t *testing.T) {
	tests := []struct {
		from, to time.Time
		want     int
	}{
		{InvasionStart, date(2022, 2, 24), 1},
		{InvasionStart, date(2022, 2, 25), 2},
		{InvasionStart, date(2023, 2, 24), 366},
		{InvasionStart, date(2026, 12, 21), 1762},
		{WarStart, date(2026, 12, 21), 4688},
		// The DST switch on 26.03.2023 does not affect the count.
		{date(2023, 3, 25), date(2023, 3, 27), 3},
		// 23:30 UTC on 23.02.2023 is already 24.02.2023 in Kyiv.
		{InvasionStart, time.Date(2023, 2, 23, 23, 30, 0, 0, time.UTC), 366},
	}
	for _, tt := range tests {
		if got := DayNumber(tt.from, tt.to); got != tt.want {
			t.Errorf("DayNumber(%s, %s) = %d, want %d",
				tt.from.Format(time.DateOnly), tt.to.Format(time.DateOnly), got, tt.want)
		}
	}
}

func TestDays(t *testing.T) {
	for n, want := range map[int]string{
		1: "1 день", 21: "21 день", 1762: "1762 дні", 1568: "1568 днів",
		2194: "2194 дні", 4688: "4688 днів", 11: "11 днів", 112: "112 днів",
	} {
		if got := Days(n); got != want {
			t.Errorf("Days(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestLasted(t *testing.T) {
	for _, tc := range []struct {
		from, to time.Time
		want     string
	}{
		// 24.02.2022–10.03.2022 is the 15th day, so it has lasted 15 days.
		{InvasionStart, time.Date(2022, time.March, 10, 9, 0, 0, 0, Kyiv), "15 днів"},
		{InvasionStart, InvasionStart, "1 день"},
		{time.Date(1914, time.July, 28, 0, 0, 0, 0, Kyiv), time.Date(1918, time.November, 11, 0, 0, 0, 0, Kyiv), "4 роки, 3 місяці, 15 днів"},
		// The last day of a month moves on to the next month.
		{InvasionStart, time.Date(2022, time.March, 31, 23, 30, 0, 0, Kyiv), "1 місяць, 8 днів"},
		{InvasionStart, time.Date(2026, time.December, 22, 12, 0, 0, 0, Kyiv), "4 роки, 9 місяців, 29 днів"},
	} {
		if got := Lasted(tc.from, tc.to).String(); got != tc.want {
			t.Errorf("Lasted(%s, %s) = %q, want %q", tc.from.Format(time.DateOnly), tc.to.Format(time.DateOnly), got, tc.want)
		}
	}
}

func TestEnglish(t *testing.T) {
	for d, want := range map[Duration]string{
		{4, 9, 29}: "4 years, 9 months, 29 days",
		{1, 1, 1}:  "1 year, 1 month, 1 day",
		{0, 0, 0}:  "0 days",
		{6, 0, 2}:  "6 years, 2 days",
	} {
		if got := d.English(); got != want {
			t.Errorf("%+v.English() = %q, want %q", d, got, want)
		}
	}
	if got := DaysEnglish(1); got != "1 day" {
		t.Errorf("DaysEnglish(1) = %q", got)
	}
	if got := DaysEnglish(1763); got != "1763 days" {
		t.Errorf("DaysEnglish(1763) = %q", got)
	}
}

func TestOrdinalEnglish(t *testing.T) {
	for n, want := range map[int]string{
		1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 11: "11th", 12: "12th", 13: "13th",
		21: "21st", 22: "22nd", 101: "101st", 111: "111th", 1763: "1763rd", 4689: "4689th", 2941: "2941st",
	} {
		if got := OrdinalEnglish(n); got != want {
			t.Errorf("OrdinalEnglish(%d) = %q, want %q", n, got, want)
		}
	}
}
