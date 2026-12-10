package garminsync

import (
	"context"
	"fmt"

	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/store"
)

const (
	// backfillChunk is how many days one request for older daily data covers, so that no
	// request asks Garmin for years at once.
	backfillChunk = 28
	// backfillChunks is how many such requests one sync makes at most; later syncs go on
	// where it stopped, so a long history fills in over a few hours of syncs.
	backfillChunks = 12
)

// backfillWindows decides which older dates of daily data one sync fetches: the dates before
// the oldest stored day, newest first, in chunks of backfillChunk days, stopping at the oldest
// activity or after backfillChunks chunks.
func backfillWindows(oldestActivity, oldestDay diary.Date) []Window {
	var windows []Window
	to := oldestDay.AddDays(-1)
	for len(windows) < backfillChunks && !to.Before(oldestActivity) {
		from := to.AddDays(-(backfillChunk - 1))
		if from.Before(oldestActivity) {
			from = oldestActivity
		}
		windows = append(windows, Window{From: from, To: to})
		to = from.AddDays(-1)
	}
	return windows
}

// backfillDays stores the daily data of the dates backfillWindows picks and returns the
// earliest date it stored, or the zero Date when there was nothing to fill in.
func backfillDays(ctx context.Context, from *garmin.Client, to *store.Store) (diary.Date, error) {
	oldestActivity, ok, err := to.OldestActivity(ctx)
	if err != nil || !ok {
		return diary.Date{}, readErr(err)
	}
	oldestDay, ok, err := to.OldestDay(ctx)
	if err != nil || !ok {
		return diary.Date{}, readErr(err)
	}
	var earliest diary.Date
	for _, w := range backfillWindows(oldestActivity, oldestDay) {
		if err := syncDays(ctx, from, to, w); err != nil {
			return earliest, fmt.Errorf("fill in older days: %w", err)
		}
		earliest = w.From
	}
	return earliest, nil
}

func readErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("sync: read the database: %w", err)
}
