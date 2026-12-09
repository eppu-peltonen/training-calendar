package web

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"training-calendar/internal/diary"
	"training-calendar/internal/garminsync"
)

type weekView struct {
	Week       diary.Week
	Activities []diary.Activity
	Totals     diary.Totals
	Health     garminsync.Health
	CSRF       string
}

func (a *app) weekPage(w http.ResponseWriter, r *http.Request) {
	a.renderWeek(w, r, "week.html")
}

// renderWeek renders this week with template name, which is the whole page or a fragment.
func (a *app) renderWeek(w http.ResponseWriter, r *http.Request, name string) {
	view, err := a.thisWeek(r.Context())
	if err != nil {
		slog.Error("read this week", "err", err)
		http.Error(w, "Could not read the training data. Check the server log.", http.StatusInternalServerError)
		return
	}
	view.CSRF = tokenOf(r.Context()).CSRF()
	render(w, http.StatusOK, name, view)
}

func (a *app) thisWeek(ctx context.Context) (weekView, error) {
	week := diary.WeekOf(a.Clock.Today())
	list, err := a.Store.ActivitiesBetween(ctx, week.Monday, week.Sunday())
	if err != nil {
		return weekView{}, fmt.Errorf("read the activities of the week of %s: %w", week.Monday, err)
	}
	h, err := a.health(ctx)
	if err != nil {
		return weekView{}, err
	}
	return weekView{Week: week, Activities: list, Totals: diary.Sum(list), Health: h}, nil
}
