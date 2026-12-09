package garminsync_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/garmin/garmintest"
	"training-calendar/internal/garminsync"
	"training-calendar/internal/store"
)

func TestWindowForBackfillsOnlyAnEmptyDatabase(t *testing.T) {
	today := diary.NewDate(2026, time.December, 8)

	recent := garminsync.WindowFor(today, false)
	if recent.From.String() != "2026-11-25" || recent.To != today {
		t.Errorf("recent window = %s to %s, want 2026-11-25 to 2026-12-08", recent.From, recent.To)
	}
	first := garminsync.WindowFor(today, true)
	if !first.From.Before(diary.NewDate(2006, time.January, 1)) || first.To != today {
		t.Errorf("first window = %s to %s, want everything up to today", first.From, first.To)
	}
}

func TestSyncingTwiceLeavesNoDuplicates(t *testing.T) {
	ctx := context.Background()
	srv := garmintest.NewServer(t, garmintest.LoadActivities(t, "../../testdata/garmin/activities.json"))
	client := garmin.New(garmin.Config{BaseURL: srv.URL, Key: garmintest.Key, HTTP: srv.Client()})
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	today := diary.NewDate(2026, time.December, 8)

	first, err := garminsync.Run(ctx, client, db, today)
	if err != nil {
		t.Fatal(err)
	}
	second, err := garminsync.Run(ctx, client, db, today)
	if err != nil {
		t.Fatal(err)
	}

	if first.Fetched != 6 || second.Fetched != 6 {
		t.Errorf("fetched %d then %d activities, want 6 each time", first.Fetched, second.Fetched)
	}
	if got := first.Oldest.String(); got != "2026-11-29" {
		t.Errorf("first sync's oldest activity is on %s, want 2026-11-29", got)
	}
	if second.Window != garminsync.WindowFor(today, false) {
		t.Errorf("second sync fetched %s to %s, want the recent days", second.Window.From, second.Window.To)
	}
	stored, err := db.ActivitiesBetween(ctx, diary.NewDate(2000, time.January, 1), today)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) != 6 {
		t.Errorf("stored %d activities after two syncs, want 6", len(stored))
	}
}

// newRun returns a fake Garmin with the saved activities and daily data, a client for it and
// an empty database.
func newRun(t *testing.T) (*garmintest.Server, *garmin.Client, *store.Store) {
	t.Helper()
	srv := garmintest.NewServer(t, garmintest.LoadActivities(t, "../../testdata/garmin/activities.json"))
	srv.SetDaily(garmintest.LoadDaily(t, "../../testdata/garmin"))
	client := garmin.New(garmin.Config{BaseURL: srv.URL, Key: garmintest.Key, HTTP: srv.Client()})
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return srv, client, db
}

func TestADayRowExistsForEachSyncedDate(t *testing.T) {
	ctx := context.Background()
	_, client, db := newRun(t)
	today := diary.NewDate(2026, time.December, 8)

	res, err := garminsync.Run(ctx, client, db, today)
	if err != nil {
		t.Fatal(err)
	}

	if res.Days != garminsync.WindowFor(today, false) {
		t.Errorf("first sync stored days %s to %s, want the recent days, as the history is shorter", res.Days.From, res.Days.To)
	}
	days, err := db.DaysBetween(ctx, diary.NewDate(2000, time.January, 1), today)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 14 || days[0].Date != res.Days.From || days[13].Date != today {
		t.Fatalf("stored %d days from %v, want one for each date from %s to %s", len(days), days, res.Days.From, today)
	}
	for _, d := range days {
		if d.Date.String() == "2026-12-03" && (d.Sleep == nil || d.HRV == nil || d.RestingHR == nil) {
			t.Errorf("3 December lacks Garmin's figures: %+v", d)
		}
	}
	if l, ok, err := db.ZoneLimits(ctx); err != nil || !ok || l.Floors[0] != 104 {
		t.Errorf("zone limits = %+v, %v, %v; want Garmin's general zones", l, ok, err)
	}
}

func TestBackfillStoresDaysFromTheOldestActivity(t *testing.T) {
	ctx := context.Background()
	srv, client, db := newRun(t)
	srv.AddActivity(json.RawMessage(`{"activityId":1,"activityType":{"typeKey":"running"},"startTimeLocal":"2026-10-01 07:00:00","startTimeGMT":"2026-10-01 04:00:00","duration":1800}`))

	res, err := garminsync.Run(ctx, client, db, diary.NewDate(2026, time.December, 8))
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Days.From.String(); got != "2026-10-01" {
		t.Errorf("first sync stored days from %s, want the oldest activity's date, 2026-10-01", got)
	}
}

func TestSavedActivityGivesTheExpectedZoneTotals(t *testing.T) {
	ctx := context.Background()
	_, client, db := newRun(t)
	if _, err := garminsync.Run(ctx, client, db, diary.NewDate(2026, time.December, 8)); err != nil {
		t.Fatal(err)
	}

	run, ok, err := db.Activity(ctx, 10000000002) // Helsinki Running, an hour
	if err != nil || !ok {
		t.Fatalf("ok %v, err %v", ok, err)
	}
	want := diary.Zones{90 * time.Second, 20 * time.Minute, 32*time.Minute + 30*time.Second, 6 * time.Minute, 0}
	if run.Zones == nil || *run.Zones != want || run.Zones.Total() != run.Duration {
		t.Errorf("zones = %v, want %v adding up to the session's hour", run.Zones, want)
	}
}
