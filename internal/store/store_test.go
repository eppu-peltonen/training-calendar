package store_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"training-calendar/internal/diary"
	"training-calendar/internal/store"
)

func open(t *testing.T, path string) *store.Store {
	t.Helper()
	s, err := store.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestOpenMigratesFromEmptyAndAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	s := open(t, path)
	if has, err := s.HasActivities(context.Background()); err != nil || has {
		t.Fatalf("new database: HasActivities = %v, %v", has, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	open(t, path) // reopening must not re-run migrations
}

func TestSavedActivityComesBackOnItsLocalDate(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	load := 61.2
	tokyo := time.FixedZone("", 9*3600)
	in := diary.Activity{
		ID: 7, Sport: "running", Name: "Tokyo Running",
		Start:    time.Date(2026, time.December, 3, 6, 15, 0, 0, tokyo), // 2 December in Helsinki
		Duration: 45 * time.Minute, Distance: 8000, Calories: 520,
		Load: &load, Raw: []byte(`{"activityId":7}`),
	}
	if err := s.SaveActivities(ctx, []diary.Activity{in}); err != nil {
		t.Fatal(err)
	}

	got, err := s.ActivitiesBetween(ctx, diary.NewDate(2026, time.December, 3), diary.NewDate(2026, time.December, 3))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d activities on 3 December, want 1", len(got))
	}
	a := got[0]
	if !a.Start.Equal(in.Start) || a.Start.Format(time.DateTime) != "2026-12-03 06:15:00" {
		t.Errorf("start = %v, want %v", a.Start, in.Start)
	}
	if a.Duration != in.Duration || a.Distance != in.Distance || a.Calories != in.Calories {
		t.Errorf("figures = %+v", a)
	}
	if a.Load == nil || *a.Load != load || a.AvgHR != nil {
		t.Errorf("optional figures: load %v, avg HR %v", a.Load, a.AvgHR)
	}
	if string(a.Raw) != string(in.Raw) {
		t.Errorf("raw = %s", a.Raw)
	}
}

func TestSavingAgainUpdatesInsteadOfDuplicating(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	a := diary.Activity{ID: 1, Sport: "walking", Start: time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC), Raw: []byte("{}")}
	if err := s.SaveActivities(ctx, []diary.Activity{a}); err != nil {
		t.Fatal(err)
	}
	a.Name = "Renamed"
	if err := s.SaveActivities(ctx, []diary.Activity{a}); err != nil {
		t.Fatal(err)
	}

	got, err := s.ActivitiesBetween(ctx, diary.NewDate(2026, time.December, 1), diary.NewDate(2026, time.December, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "Renamed" {
		t.Errorf("got %+v, want one renamed activity", got)
	}
}

func TestSavedActivityKeepsItsZoneTotals(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	zones := diary.Zones{90 * time.Second, 20 * time.Minute, 32*time.Minute + 30*time.Second, 6 * time.Minute, 0}
	start := time.Date(2026, time.November, 30, 7, 0, 0, 0, time.UTC)
	in := []diary.Activity{
		{ID: 1, Sport: "running", Start: start, Zones: &zones, Raw: []byte("{}")},
		{ID: 2, Sport: "yoga", Start: start.Add(time.Hour), Raw: []byte("{}")},
	}
	if err := s.SaveActivities(ctx, in); err != nil {
		t.Fatal(err)
	}

	run, ok, err := s.Activity(ctx, 1)
	if err != nil || !ok {
		t.Fatalf("Activity(1): ok %v, err %v", ok, err)
	}
	if run.Zones == nil || *run.Zones != zones || run.Zones.Total() != time.Hour {
		t.Errorf("zones = %v, want %v adding up to an hour", run.Zones, zones)
	}
	if yoga, _, _ := s.Activity(ctx, 2); yoga.Zones != nil {
		t.Errorf("an activity saved without zones has %v", *yoga.Zones)
	}
	if _, ok, err := s.Activity(ctx, 3); ok || err != nil {
		t.Errorf("Activity(3), never saved: ok %v, err %v", ok, err)
	}
}

func TestNoteAndExclusionSurviveTheNextSync(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	a := diary.Activity{ID: 1, Sport: "running", Start: time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC), Raw: []byte("{}")}
	if err := s.SaveActivities(ctx, []diary.Activity{a}); err != nil {
		t.Fatal(err)
	}
	if ok, err := s.SetNote(ctx, 1, "Legs heavy after Sunday."); err != nil || !ok {
		t.Fatalf("SetNote: ok %v, err %v", ok, err)
	}
	if ok, err := s.SetExcluded(ctx, 1, true); err != nil || !ok {
		t.Fatalf("SetExcluded: ok %v, err %v", ok, err)
	}
	if err := s.SaveActivities(ctx, []diary.Activity{a}); err != nil { // Garmin sends it again
		t.Fatal(err)
	}

	got, _, err := s.Activity(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Note != "Legs heavy after Sunday." || !got.Excluded {
		t.Errorf("after a sync: note %q, excluded %v", got.Note, got.Excluded)
	}
	if ok, err := s.SetNote(ctx, 2, "no such session"); ok || err != nil {
		t.Errorf("SetNote on a missing activity: ok %v, err %v", ok, err)
	}
}

func TestDaysAreReplacedAndReadInOrder(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	sleep, hrv, rhr := 7*time.Hour+20*time.Minute, 61.0, 47.0
	first, second := diary.NewDate(2026, time.December, 1), diary.NewDate(2026, time.December, 2)
	if err := s.SaveDays(ctx, []diary.Day{{Date: second, HRV: &hrv}, {Date: first}}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDays(ctx, []diary.Day{{Date: second, Sleep: &sleep, RestingHR: &rhr}}); err != nil {
		t.Fatal(err)
	}

	got, err := s.DaysBetween(ctx, first, second)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Date != first || got[1].Date != second {
		t.Fatalf("days = %+v, want 1 and 2 December", got)
	}
	if d := got[1]; d.Sleep == nil || *d.Sleep != sleep || d.RestingHR == nil || *d.RestingHR != rhr || d.HRV != nil {
		t.Errorf("2 December = %+v, want Garmin's latest figures", d)
	}
}

func TestZoneLimitsAreStoredOnce(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	if _, ok, err := s.ZoneLimits(ctx); ok || err != nil {
		t.Fatalf("new database: ok %v, err %v", ok, err)
	}
	for _, l := range []diary.ZoneLimits{
		{Floors: [5]int{100, 120, 140, 160, 180}, Max: 200},
		{Floors: [5]int{104, 124, 145, 165, 186}, Max: 207},
	} {
		if err := s.SaveZoneLimits(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	got, ok, err := s.ZoneLimits(ctx)
	if err != nil || !ok || got != (diary.ZoneLimits{Floors: [5]int{104, 124, 145, 165, 186}, Max: 207}) {
		t.Errorf("zone limits = %+v, %v, %v; want the latest", got, ok, err)
	}
}
