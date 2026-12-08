package web

import (
	"context"
	"log/slog"
	"net/http"
)

// sync syncs from Garmin and answers with the sync status, plus this week's list swapped in
// out of band so that new workouts show. A failed sync is not an error here: it is recorded
// in the store and the status shows it.
func (a *app) sync(w http.ResponseWriter, r *http.Request) {
	// The sync finishes even if the page that asked for it closes.
	if err := a.Sync(context.WithoutCancel(r.Context())); err != nil {
		slog.Warn("sync from Garmin", "err", err)
	}
	a.renderWeek(w, r, "synced")
}
