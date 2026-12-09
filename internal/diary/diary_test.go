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

func TestSumLeavesOutExcludedActivities(t *testing.T) {
	got := diary.Sum([]diary.Activity{
		{Duration: 30 * time.Minute, Distance: 5000, Calories: 300},
		{Duration: time.Hour, Distance: 20000, Calories: 900, Excluded: true},
	})
	want := diary.Totals{Sessions: 1, Duration: 30 * time.Minute, Distance: 5000, Calories: 300}
	if got != want {
		t.Errorf("Sum = %+v, want %+v", got, want)
	}
}

func ptr(f float64) *float64 { return &f }

// session is an activity with load on day d of December 2026.
func session(d int, load *float64) diary.Activity {
	return diary.Activity{Start: time.Date(2026, time.December, d, 12, 0, 0, 0, time.UTC), Load: load}
}

func TestEffortComparesLoadWithTheNinetyDayAverage(t *testing.T) {
	history := []diary.Activity{session(1, ptr(100)), session(2, ptr(100)), session(3, ptr(100))}
	for _, c := range []struct {
		load float64
		dots int
	}{{40, 1}, {80, 2}, {100, 3}, {150, 4}, {200, 5}} {
		a := session(4, ptr(c.load))
		a.AerobicEffect = ptr(0.5) // ignored while there is load
		got := diary.EffortOf(a, history)
		if got != (diary.Effort{Dots: c.dots, Source: diary.EffortFromLoad}) {
			t.Errorf("load %v against an average of 100: %+v, want %d dots from load", c.load, got, c.dots)
		}
	}
}

func TestEffortAverageIgnoresOldExcludedAndLoadlessSessions(t *testing.T) {
	old := diary.Activity{Start: time.Date(2026, time.August, 1, 12, 0, 0, 0, time.UTC), Load: ptr(1000)}
	excluded := session(2, ptr(1000))
	excluded.Excluded = true
	later := session(20, ptr(1000))
	history := []diary.Activity{old, excluded, later, session(3, nil), session(5, ptr(100))}

	if got := diary.EffortOf(session(10, ptr(100)), history); got.Dots != 3 || got.Source != diary.EffortFromLoad {
		t.Errorf("effort = %+v, want 3 dots from load against the one counted session", got)
	}
}

func TestEffortFallsBackToAerobicTrainingEffect(t *testing.T) {
	for _, c := range []struct {
		effect float64
		dots   int
	}{{0, 0}, {0.8, 1}, {2.5, 3}, {3.4, 3}, {5, 5}} {
		a := session(4, nil)
		a.AerobicEffect = ptr(c.effect)
		if got := diary.EffortOf(a, nil); got != (diary.Effort{Dots: c.dots, Source: diary.EffortFromAerobicEffect}) {
			t.Errorf("aerobic effect %v: %+v, want %d dots from training effect", c.effect, got, c.dots)
		}
	}
	noAverage := session(4, ptr(80))
	noAverage.AerobicEffect = ptr(2)
	if got := diary.EffortOf(noAverage, nil); got.Source != diary.EffortFromAerobicEffect || got.Dots != 2 {
		t.Errorf("load with no history: %+v, want 2 dots from training effect", got)
	}
	if got := diary.EffortOf(session(4, nil), nil); got.Source != diary.EffortUnknown {
		t.Errorf("no load and no training effect: %+v, want no mark", got)
	}
}

func TestZoneLimitsGiveEachZonesRange(t *testing.T) {
	l := diary.ZoneLimits{Floors: [5]int{104, 124, 145, 165, 186}, Max: 207}
	if lo, hi := l.Range(1); lo != 104 || hi != 123 {
		t.Errorf("zone 1 = %d–%d, want 104–123", lo, hi)
	}
	if lo, hi := l.Range(5); lo != 186 || hi != 207 {
		t.Errorf("zone 5 = %d–%d, want 186–207", lo, hi)
	}
	if !l.Valid() || (diary.ZoneLimits{Floors: [5]int{104, 100, 145, 165, 186}, Max: 207}).Valid() {
		t.Error("Valid is wrong")
	}
}

func TestPaceIsForSportsOnFoot(t *testing.T) {
	run := diary.Activity{Sport: "trail_running", Distance: 10000, Duration: 50 * time.Minute}
	if s, ok := run.Speed(); !ok || s != 10000.0/3000 || !run.ShowsPace() {
		t.Errorf("trail run: speed %v %v, pace %v", s, ok, run.ShowsPace())
	}
	if (diary.Activity{Sport: "road_biking"}).ShowsPace() {
		t.Error("cycling shows pace")
	}
	if _, ok := (diary.Activity{Sport: "strength_training", Duration: time.Hour}).Speed(); ok {
		t.Error("a session without distance has a speed")
	}
}

func TestKindOfSortsGarminSportKeys(t *testing.T) {
	for sport, want := range map[string]diary.SportKind{
		"running":              diary.SportRun,
		"trail_running":        diary.SportRun,
		"walking":              diary.SportWalk,
		"hiking":               diary.SportWalk,
		"cycling":              diary.SportBike,
		"road_biking":          diary.SportBike,
		"cross_country_skiing": diary.SportSki,
		"strength_training":    diary.SportStrength,
		"paddleboarding":       diary.SportOther,
	} {
		if got := diary.KindOf(sport); got != want {
			t.Errorf("KindOf(%q) = %v, want %v", sport, got, want)
		}
	}
}

func TestParseDateRejectsOtherLayouts(t *testing.T) {
	if _, err := diary.ParseDate("8.12.2026"); err == nil {
		t.Error("ParseDate accepted 8.12.2026")
	}
}
