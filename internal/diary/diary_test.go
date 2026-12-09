package diary_test

import (
	"testing"
	"time"

	"training-calendar/internal/diary"
)

func TestWeekOfRunsMondayToSunday(t *testing.T) {
	cases := []struct{ day, monday string }{
		{"2026-12-07", "2026-12-07"}, // Monday
		{"2026-12-08", "2026-12-07"},
		{"2026-12-13", "2026-12-07"}, // Sunday
		{"2026-12-14", "2026-12-14"},
		{"2027-01-01", "2026-12-28"}, // across the year
	}
	for _, c := range cases {
		d, err := diary.ParseDate(c.day)
		if err != nil {
			t.Fatal(err)
		}
		w := diary.WeekOf(d)
		if got := w.Monday.String(); got != c.monday {
			t.Errorf("WeekOf(%s).Monday = %s, want %s", c.day, got, c.monday)
		}
		if got := w.Sunday().Weekday(); got != time.Sunday {
			t.Errorf("WeekOf(%s).Sunday() is a %s", c.day, got)
		}
	}
}

func TestDaysUntilCountsCalendarDays(t *testing.T) {
	d := diary.NewDate(2026, time.December, 8)
	for _, c := range []struct {
		to   diary.Date
		want int
	}{
		{d, 0},
		{diary.NewDate(2026, time.December, 18), 10},
		{diary.NewDate(2027, time.March, 29), 111}, // across the change to summer time
		{diary.NewDate(2026, time.December, 1), -7},
	} {
		if got := d.DaysUntil(c.to); got != c.want {
			t.Errorf("DaysUntil(%s) = %d, want %d", c.to, got, c.want)
		}
	}
	if !(diary.Date{}).IsZero() || d.IsZero() {
		t.Error("IsZero is wrong")
	}
}

func TestLocalDateUsesWhereTheSessionHappened(t *testing.T) {
	// 23:30 in New York on 1 December is already 2 December in Helsinki.
	ny := time.FixedZone("", -5*3600)
	a := diary.Activity{Start: time.Date(2026, time.December, 1, 23, 30, 0, 0, ny)}

	if got := a.LocalDate().String(); got != "2026-12-01" {
		t.Errorf("LocalDate() = %s, want 2026-12-01", got)
	}
}

func TestSumAddsEveryActivity(t *testing.T) {
	got := diary.Sum([]diary.Activity{
		{Duration: 30 * time.Minute, Distance: 5000, Calories: 300},
		{Duration: time.Hour, Distance: 0, Calories: 450.5},
	})
	want := diary.Totals{Sessions: 2, Duration: 90 * time.Minute, Distance: 5000, Calories: 750.5}
	if got != want {
		t.Errorf("Sum = %+v, want %+v", got, want)
	}
}

func TestParseDateRejectsOtherLayouts(t *testing.T) {
	if _, err := diary.ParseDate("8.12.2026"); err == nil {
		t.Error("ParseDate accepted 8.12.2026")
	}
}
