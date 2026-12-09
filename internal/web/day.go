package web

import (
	"context"
	"fmt"
	"net/http"

	"training-calendar/internal/diary"
)

// sessionRow is a session in a list, with its effort mark.
type sessionRow struct {
	diary.Activity
	Effort diary.Effort
}

type dayView struct {
	Date     diary.Date
	Sessions []sessionRow
	Plans    []diary.Plan
	Day      diary.Day // its figures are nil when Garmin has none for the date
	CSRF     string
}

func (a *app) dayPage(w http.ResponseWriter, r *http.Request) {
	date, ok := pathDate(w, r, "/day/2026-12-08")
	if !ok {
		return
	}
	view, err := a.day(r.Context(), date)
	if err != nil {
		failed(w, "read the day", err)
		return
	}
	view.CSRF = tokenOf(r.Context()).CSRF()
	render(w, http.StatusOK, "day.html", view)
}

func (a *app) day(ctx context.Context, date diary.Date) (dayView, error) {
	history, err := a.Store.ActivitiesBetween(ctx, diary.EffortHistoryFrom(date), date)
	if err != nil {
		return dayView{}, fmt.Errorf("read the activities up to %s: %w", date, err)
	}
	days, err := a.Store.DaysBetween(ctx, date, date)
	if err != nil {
		return dayView{}, fmt.Errorf("read the daily data of %s: %w", date, err)
	}
	plans, err := a.Store.PlansBetween(ctx, date, date)
	if err != nil {
		return dayView{}, fmt.Errorf("read the plans of %s: %w", date, err)
	}
	view := dayView{Date: date, Day: diary.Day{Date: date}, Plans: plans}
	if len(days) == 1 {
		view.Day = days[0]
	}
	for _, act := range history {
		if act.LocalDate() == date {
			view.Sessions = append(view.Sessions, sessionRow{Activity: act, Effort: diary.EffortOf(act, history)})
		}
	}
	return view, nil
}
