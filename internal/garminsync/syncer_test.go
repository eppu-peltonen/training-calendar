package garminsync_test

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/garmin/garmintest"
	"training-calendar/internal/garminsync"
	"training-calendar/internal/store"
)

var syncTime = time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC)

func newSyncer(t *testing.T) (*garminsync.Syncer, *garmintest.Server, *store.Store) {
	t.Helper()
	srv := garmintest.NewServer(t, garmintest.LoadActivities(t, "../../testdata/garmin/activities.json"))
	client := garmin.New(garmin.Config{BaseURL: srv.URL, Key: garmintest.Key, HTTP: srv.Client()})
	db, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	clock := diary.Clock{Now: func() time.Time { return syncTime }, Home: time.UTC}
	return garminsync.NewSyncer(client, db, clock), srv, db
}

func TestGarminFailureIsRecordedInSyncState(t *testing.T) {
	ctx := context.Background()
	syncer, srv, db := newSyncer(t)
	if err := syncer.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	srv.Fail(http.StatusServiceUnavailable)

	if err := syncer.Sync(ctx); err == nil {
		t.Fatal("a sync against a failing Garmin succeeded")
	}

	st, err := db.SyncState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(st.LastError, "503") || !st.LastAttempt.Equal(syncTime) || !st.LastSuccess.Equal(syncTime) {
		t.Errorf("sync state = %+v, want the 503 failure after the earlier success", st)
	}
}

func TestSyncsNeverOverlap(t *testing.T) {
	ctx := context.Background()
	syncer, srv, db := newSyncer(t)
	release := srv.Hold()
	var wg sync.WaitGroup
	errs := make(chan error, 3)
	start := func() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- syncer.Sync(ctx)
		}()
	}
	start()
	for srv.ListRequests() == 0 {
		time.Sleep(time.Millisecond) // until the first sync is waiting on Garmin
	}
	start()
	start()
	time.Sleep(20 * time.Millisecond)
	release()
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	if n := srv.MaxInFlight(); n != 1 {
		t.Errorf("%d syncs reached Garmin at the same time, want 1", n)
	}
	if st, _ := db.SyncState(ctx); st.LastError != "" || !st.LastSuccess.Equal(syncTime) {
		t.Errorf("sync state = %+v, want a success", st)
	}
}

func TestHealthWarnsFromFourteenDaysBeforeTheKeyExpires(t *testing.T) {
	today := diary.NewDate(2026, time.December, 8)
	for _, c := range []struct {
		expires diary.Date
		warn    bool
	}{
		{diary.Date{}, false},
		{today.AddDays(15), false},
		{today.AddDays(14), true},
		{today.AddDays(10), true},
		{today.AddDays(-1), true},
	} {
		h := garminsync.HealthOf(store.SyncState{KeyExpires: c.expires}, today)
		if h.KeyWarning != c.warn {
			t.Errorf("key expiring %s: warning %v, want %v", c.expires, h.KeyWarning, c.warn)
		}
	}
	if h := garminsync.HealthOf(store.SyncState{KeyExpires: today.AddDays(10)}, today); h.KeyDaysLeft != 10 {
		t.Errorf("KeyDaysLeft = %d, want 10", h.KeyDaysLeft)
	}
}

func TestHealthShowsOnlyTheLatestFailure(t *testing.T) {
	ok := syncTime
	failed := ok.Add(30 * time.Minute)
	h := garminsync.HealthOf(store.SyncState{LastAttempt: failed, LastSuccess: ok, LastError: "Garmin answered 503"}, diary.NewDate(2026, time.December, 8))
	if h.Failure != "Garmin answered 503" || !h.FailedAt.Equal(failed) || !h.LastSuccess.Equal(ok) {
		t.Errorf("health = %+v", h)
	}
	if h := garminsync.HealthOf(store.SyncState{LastAttempt: ok, LastSuccess: ok}, diary.NewDate(2026, time.December, 8)); h.Failure != "" {
		t.Errorf("a successful sync shows the failure %q", h.Failure)
	}
}
