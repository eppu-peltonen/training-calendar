package store_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"training-calendar/internal/diary"
	"training-calendar/internal/store"
)

func TestSyncStateKeepsTheLastSuccessThroughAFailure(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	if st, err := s.SyncState(ctx); err != nil || st != (store.SyncState{}) {
		t.Fatalf("new database: SyncState = %+v, %v; want nothing recorded", st, err)
	}
	ok := time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC)
	failed := ok.Add(30 * time.Minute)
	expires := diary.NewDate(2027, time.March, 1)
	if err := s.RecordSyncSuccess(ctx, ok); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordSyncFailure(ctx, failed, "Garmin answered 503"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetKeyExpiry(ctx, expires); err != nil {
		t.Fatal(err)
	}

	st, err := s.SyncState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := store.SyncState{LastAttempt: failed, LastSuccess: ok, LastError: "Garmin answered 503", KeyExpires: expires}
	if !st.LastAttempt.Equal(want.LastAttempt) || !st.LastSuccess.Equal(want.LastSuccess) ||
		st.LastError != want.LastError || st.KeyExpires != want.KeyExpires {
		t.Errorf("SyncState = %+v, want %+v", st, want)
	}

	if err := s.RecordSyncSuccess(ctx, failed.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if st, _ := s.SyncState(ctx); st.LastError != "" {
		t.Errorf("a success left the error %q", st.LastError)
	}
}

func TestSessionIsValidUntilItExpires(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	now := time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC)
	if err := s.CreateSession(ctx, "abc", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		id   string
		at   time.Time
		want bool
	}{
		{"abc", now, true},
		{"other", now, false},
		{"abc", now.Add(time.Hour), false},
	} {
		if got, err := s.SessionValid(ctx, c.id, c.at); err != nil || got != c.want {
			t.Errorf("SessionValid(%s, %s) = %v, %v; want %v", c.id, c.at, got, err, c.want)
		}
	}
}

func TestSnapshotOpensWithTheSameData(t *testing.T) {
	dir := t.TempDir()
	s := open(t, filepath.Join(dir, "app.db"))
	ctx := context.Background()
	a := diary.Activity{ID: 1, Sport: "running", Start: time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC), Raw: []byte("{}")}
	if err := s.SaveActivities(ctx, []diary.Activity{a}); err != nil {
		t.Fatal(err)
	}
	snapshot := filepath.Join(dir, "snapshot.db")
	if err := s.SnapshotTo(ctx, snapshot); err != nil {
		t.Fatal(err)
	}

	restored := open(t, snapshot)
	got, err := restored.ActivitiesBetween(ctx, diary.NewDate(2026, time.December, 1), diary.NewDate(2026, time.December, 1))
	if err != nil || len(got) != 1 {
		t.Errorf("the snapshot has %d activities (%v), want 1", len(got), err)
	}
	if err := s.SnapshotTo(ctx, snapshot); err == nil {
		t.Error("a snapshot overwrote an existing file")
	}
}
