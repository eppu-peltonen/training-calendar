package garminsync_test

import (
	"context"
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
