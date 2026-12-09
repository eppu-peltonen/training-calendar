package backup_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"training-calendar/internal/backup"
	"training-calendar/internal/diary"
	"training-calendar/internal/store"
)

func TestDailySnapshotsKeepTheNewestThirty(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := store.Open(ctx, filepath.Join(root, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	dir := filepath.Join(root, "snapshots")
	start := time.Date(2026, time.December, 8, 3, 0, 0, 0, time.UTC)

	for day := range 32 {
		for hour := range 24 { // checked hourly, as the server does
			now := start.Add(time.Duration(day*24+hour) * time.Hour)
			if err := backup.SnapshotIfDue(ctx, db, dir, now); err != nil {
				t.Fatal(err)
			}
		}
	}

	names := list(t, dir)
	// Checks ran from 8 Dec 03:00 to 9 Jan 02:00: a snapshot at the start and then at the first
	// check of each UTC day makes 33, and the oldest three are deleted.
	if len(names) != 30 {
		t.Fatalf("%d snapshots, want 30: %v", len(names), names)
	}
	if names[0] != "training-calendar-20261211T000000Z.db" || names[29] != "training-calendar-20270109T000000Z.db" {
		t.Errorf("want one snapshot a day from 11 Dec to 9 Jan: %v", names)
	}
}

func TestHalfWrittenSnapshotLeftByACrashIsRemoved(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := store.Open(ctx, filepath.Join(root, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	dir := filepath.Join(root, "snapshots")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "training-calendar-20261207T030000Z.db.partial"), []byte("half"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := backup.SnapshotIfDue(ctx, db, dir, time.Date(2026, time.December, 8, 3, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}

	names := list(t, dir)
	if len(names) != 1 || filepath.Ext(names[0]) != ".db" {
		t.Errorf("snapshot directory holds %v, want exactly one .db snapshot and no .partial file", names)
	}
}

func TestSnapshotRestoresTheData(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := store.Open(ctx, filepath.Join(root, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	a := diary.Activity{ID: 1, Sport: "running", Start: time.Date(2026, time.December, 1, 8, 0, 0, 0, time.UTC), Raw: []byte("{}")}
	if err := db.SaveActivities(ctx, []diary.Activity{a}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "snapshots")
	if err := backup.SnapshotIfDue(ctx, db, dir, time.Date(2026, time.December, 8, 3, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}

	restored, err := store.Open(ctx, filepath.Join(dir, list(t, dir)[0]))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = restored.Close() })
	if has, err := restored.HasActivities(ctx); err != nil || !has {
		t.Errorf("the restored snapshot has no activities (%v)", err)
	}
}

func list(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}
