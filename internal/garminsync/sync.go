// Package garminsync copies activities from Garmin into the store.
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

// Result says what one sync did.
type Result struct {
	Window  Window
	Fetched int
	// Oldest is the earliest local date among the fetched activities; on the first sync it
	// shows how far back Garmin's history goes. It is the zero Date when nothing was fetched.
	Oldest diary.Date
}

// Run fetches the window WindowFor picks and saves the activities, replacing stored copies.
func Run(ctx context.Context, from *garmin.Client, to *store.Store, today diary.Date) (Result, error) {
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

func oldest(activities []diary.Activity) diary.Date {
	var first diary.Date
	for i, a := range activities {
		if d := a.LocalDate(); i == 0 || d.Before(first) {
			first = d
		}
	}
	return first
}
