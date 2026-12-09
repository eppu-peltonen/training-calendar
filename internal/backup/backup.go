// Package backup keeps daily snapshots of the database in a directory, which the server host's
// own backup copies elsewhere. It owns the snapshot names and how many are kept.
package backup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"training-calendar/internal/store"
)

const (
	keep = 30 // snapshots kept, one a day; older ones are deleted

	prefix = "training-calendar-"
	suffix = ".db"
	// partial marks a snapshot still being written.
	partial = ".partial"
	layout  = "20060102T150405Z" // UTC; names sort in time order
)

// SnapshotIfDue writes a snapshot of db into dir unless one was taken on now's UTC date, then
// deletes all but the newest 30. It creates dir if needed. Calling it every hour takes one
// snapshot a day.
func SnapshotIfDue(ctx context.Context, db *store.Store, dir string, now time.Time) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create the snapshot directory (set SNAPSHOT_DIR to a writable one): %w", err)
	}
	taken, err := snapshots(dir)
	if err != nil {
		return err
	}
	if !due(taken, now) {
		return nil
	}
	if err := removePartials(dir); err != nil {
		return err
	}
	name := prefix + now.UTC().Format(layout) + suffix
	// Written under another name first, so that a crash cannot leave half a snapshot that
	// looks whole.
	path := filepath.Join(dir, name)
	if err := db.SnapshotTo(ctx, path+partial); err != nil {
		if rerr := os.Remove(path + partial); rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
			return errors.Join(err, fmt.Errorf("remove the failed snapshot: %w", rerr))
		}
		return err
	}
	if err := os.Rename(path+partial, path); err != nil {
		return fmt.Errorf("name the snapshot: %w", err)
	}
	var errs []error
	for _, old := range expired(append(taken, name)) {
		errs = append(errs, os.Remove(filepath.Join(dir, old)))
	}
	return errors.Join(errs...)
}

// removePartials deletes snapshots left half written in dir by a crash. A finished snapshot
// is renamed in one step, so none of them is a whole one.
func removePartials(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("list snapshots: %w", err)
	}
	var errs []error
	for _, e := range entries {
		if n := e.Name(); strings.HasPrefix(n, prefix) && strings.HasSuffix(n, partial) && e.Type().IsRegular() {
			if err := os.Remove(filepath.Join(dir, n)); err != nil && !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, fmt.Errorf("remove a half-written snapshot: %w", err))
			}
		}
	}
	return errors.Join(errs...)
}

// snapshots lists the snapshot names in dir, oldest first.
func snapshots(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("list snapshots: %w", err)
	}
	var names []string
	for _, e := range entries {
		if _, ok := takenAt(e.Name()); ok && e.Type().IsRegular() {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}

// due decides whether a snapshot is needed at now, given the existing ones oldest first.
func due(taken []string, now time.Time) bool {
	if len(taken) == 0 {
		return true
	}
	newest, _ := takenAt(taken[len(taken)-1])
	y1, m1, d1 := newest.Date()
	y2, m2, d2 := now.UTC().Date()
	return y1 != y2 || m1 != m2 || d1 != d2
}

// expired picks the snapshots to delete from names, oldest first.
func expired(names []string) []string {
	if len(names) <= keep {
		return nil
	}
	return names[:len(names)-keep]
}

func takenAt(name string) (time.Time, bool) {
	stamp, ok := strings.CutPrefix(name, prefix)
	if !ok {
		return time.Time{}, false
	}
	stamp, ok = strings.CutSuffix(stamp, suffix)
	if !ok {
		return time.Time{}, false
	}
	t, err := time.Parse(layout, stamp)
	return t, err == nil
}
