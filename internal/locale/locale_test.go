package locale_test

import (
	"testing"
	"time"

	"training-calendar/internal/locale"
)

func TestDecimalHasACommaInFinnish(t *testing.T) {
	for _, c := range []struct {
		lang   locale.Lang
		f      float64
		places int
		want   string
	}{
		{locale.English, 12.345, 2, "12.35"},
		{locale.Finnish, 12.345, 2, "12,35"},
		{locale.Finnish, 1050, 0, "1050"},
		{locale.Finnish, 3.04, 1, "3,0"},
	} {
		if got := c.lang.Decimal(c.f, c.places); got != c.want {
			t.Errorf("%s Decimal(%v, %d) = %q, want %q", c.lang.Code(), c.f, c.places, got, c.want)
		}
	}
}

func TestDurations(t *testing.T) {
	if got := locale.HoursMinutes(65*time.Minute + 31*time.Second); got != "1:06" {
		t.Errorf("HoursMinutes = %q, want 1:06", got)
	}
	if got := locale.MinutesSeconds(5*time.Minute + 7*time.Second); got != "5:07" {
		t.Errorf("MinutesSeconds = %q, want 5:07", got)
	}
}

func TestDatesInBothLanguages(t *testing.T) {
	at := time.Date(2026, time.December, 8, 7, 5, 0, 0, time.UTC) // a Tuesday
	for _, c := range []struct {
		style  locale.Style
		en, fi string
	}{
		{locale.DayMonthYear, "8 Dec 2026", "8.12.2026"},
		{locale.DayMonth, "8 Dec", "8.12."},
		{locale.FullDate, "Tuesday 8 December 2026", "tiistai 8.12.2026"},
		{locale.WeekdayDayMonth, "Tuesday 8 December", "tiistai 8.12."},
		{locale.ShortWeekday, "Tue", "ti"},
		{locale.ShortDay, "Tue 8", "ti 8."},
		{locale.ShortDayMonth, "Tue 8 Dec", "ti 8.12."},
		{locale.DayTime, "Tue 8 Dec 07:05", "ti 8.12. klo 07.05"},
		{locale.DateTime, "Tue 8 Dec 2026 07:05", "ti 8.12.2026 klo 07.05"},
		{locale.Clock, "07:05", "07.05"},
		{locale.MonthYear, "December 2026", "joulukuu 2026"},
		{locale.ShortMonth, "Dec", "joulu"},
	} {
		if got := locale.English.Date(at, c.style); got != c.en {
			t.Errorf("English style %d = %q, want %q", c.style, got, c.en)
		}
		if got := locale.Finnish.Date(at, c.style); got != c.fi {
			t.Errorf("Finnish style %d = %q, want %q", c.style, got, c.fi)
		}
	}
	jan := time.Date(2027, time.January, 3, 0, 0, 0, 0, time.UTC) // a Sunday
	if got := locale.Finnish.Date(jan, locale.FullDate); got != "sunnuntai 3.1.2027" {
		t.Errorf("Finnish 3 January 2027 = %q", got)
	}
	if got := locale.Finnish.Date(jan, locale.ShortMonth); got != "tammi" {
		t.Errorf("Finnish short January = %q", got)
	}
}

func TestLanguageFromTagAndHeader(t *testing.T) {
	if l, ok := locale.ParseLang("fi"); !ok || l != locale.Finnish {
		t.Errorf("ParseLang(fi) = %v, %v", l, ok)
	}
	if _, ok := locale.ParseLang("sv"); ok {
		t.Error("ParseLang(sv) is ok; the app speaks no Swedish")
	}
	for header, want := range map[string]locale.Lang{
		"fi-FI,fi;q=0.9,en;q=0.8": locale.Finnish,
		"sv-FI, en-GB;q=0.8":      locale.English,
		"en-US,fi;q=0.5":          locale.English,
		"de":                      locale.English,
		"":                        locale.English,
	} {
		if got := locale.Preferred(header); got != want {
			t.Errorf("Preferred(%q) = %s, want %s", header, got.Code(), want.Code())
		}
	}
}
