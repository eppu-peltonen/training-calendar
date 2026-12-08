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
