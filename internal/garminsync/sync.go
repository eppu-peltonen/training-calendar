// Package garminsync copies activities, daily data and heart rate zones from Garmin into the
// store.
package garminsync

import (
	"context"
	"fmt"

	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/store"
)

// recentDays is how many days, today included, each sync fetches again so that edits and late
// uploads are picked up.
const recentDays = 14

// backfillFrom is where the first sync starts. It is earlier than any Garmin history, so the
// first sync takes everything the API is willing to return.
var backfillFrom = diary.NewDate(2000, 1, 1)

// Window is the range of dates one sync fetches, both ends included.
type Window struct {
	From, To diary.Date
}

// WindowFor decides what to fetch: the recent days, or everything when nothing is stored yet.
func WindowFor(today diary.Date, empty bool) Window {
	if empty {
		return Window{From: backfillFrom, To: today}
	}
	return Window{From: today.AddDays(-(recentDays - 1)), To: today}
}

// daysWindow decides which dates daily data is fetched and stored for: the activity window,
// except that a backfill starts at the oldest activity it found, or at the recent days when
// that is later, rather than decades back.
func daysWindow(activities Window, oldest diary.Date) Window {
	if activities.From != backfillFrom {
		return activities
	}
	w := WindowFor(activities.To, false)
	if !oldest.IsZero() && oldest.Before(w.From) {
		w.From = oldest
	}
	return w
}

// Result says what one sync did.
type Result struct {
	Window  Window
	Fetched int
	// Oldest is the earliest local date among the fetched activities; on the first sync it
	// shows how far back Garmin's history goes. It is the zero Date when nothing was fetched.
	Oldest diary.Date
	Days   Window // the dates whose daily data was stored
}

// Run fetches the window WindowFor picks and saves the activities, replacing stored copies;
// then it stores a day for each date of daysWindow and the heart rate zone limits.
func Run(ctx context.Context, from *garmin.Client, to *store.Store, today diary.Date) (Result, error) {
	res, err := syncActivities(ctx, from, to, today)
	if err != nil {
		return Result{}, err
	}
	res.Days = daysWindow(res.Window, res.Oldest)
	if err := syncDays(ctx, from, to, res.Days); err != nil {
		return Result{}, err
	}
	if err := syncZones(ctx, from, to); err != nil {
		return Result{}, err
	}
	return res, nil
}

func syncActivities(ctx context.Context, from *garmin.Client, to *store.Store, today diary.Date) (Result, error) {
	has, err := to.HasActivities(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("sync: read the database: %w", err)
	}
	w := WindowFor(today, !has)
	activities, err := from.Activities(ctx, w.From, w.To)
	if err != nil {
		return Result{}, fmt.Errorf("sync %s to %s: %w", w.From, w.To, err)
	}
	if err := to.SaveActivities(ctx, activities); err != nil {
		return Result{}, fmt.Errorf("sync: save activities: %w", err)
	}
	return Result{Window: w, Fetched: len(activities), Oldest: oldest(activities)}, nil
}

func syncDays(ctx context.Context, from *garmin.Client, to *store.Store, w Window) error {
	got, err := from.Days(ctx, w.From, w.To)
	if err != nil {
		return fmt.Errorf("sync daily data %s to %s: %w", w.From, w.To, err)
	}
	if err := to.SaveDays(ctx, everyDay(w, got)); err != nil {
		return fmt.Errorf("sync: save daily data: %w", err)
	}
	return nil
}

func syncZones(ctx context.Context, from *garmin.Client, to *store.Store) error {
	limits, ok, err := from.HeartRateZones(ctx)
	if err != nil {
		return fmt.Errorf("sync heart rate zones: %w", err)
	}
	if !ok {
		return nil
	}
	if err := to.SaveZoneLimits(ctx, limits); err != nil {
		return fmt.Errorf("sync: save heart rate zones: %w", err)
	}
	return nil
}

// everyDay returns one day for each date of w, with Garmin's figures where got has them.
func everyDay(w Window, got []diary.Day) []diary.Day {
	byDate := make(map[string]diary.Day, len(got))
	for _, d := range got {
		byDate[d.Date.String()] = d
	}
	var days []diary.Day
	for d := w.From; !w.To.Before(d); d = d.AddDays(1) {
		day, ok := byDate[d.String()]
		if !ok {
			day = diary.Day{Date: d}
		}
		days = append(days, day)
	}
	return days
}

func oldest(activities []diary.Activity) diary.Date {
	var first diary.Date
	for i, a := range activities {
		if d := a.LocalDate(); i == 0 || d.Before(first) {
			first = d
		}
	}
	return first
}
