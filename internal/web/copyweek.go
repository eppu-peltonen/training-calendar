package web

import (
	"net/http"

	"training-calendar/internal/diary"
)

// copyDialog is the dialog that copies a week's plans to another week. Copied is how many it
// copied, once it has.
type copyDialog struct {
	From    diary.Week
	To      string  // a day of the week to copy to, as the user wrote it
	Problem message // its Key is "" when there is none
	Copied  int
	ToWeek  diary.Week
}

func (a *app) copyWeekDialog(w http.ResponseWriter, r *http.Request) {
	if d, ok := pathDate(w, r, "/week/2026-12-07/copy"); ok {
		from := diary.WeekOf(d)
		render(w, r, http.StatusOK, "copy-dialog", copyDialog{From: from, To: from.Next().Monday.String()})
	}
}

func (a *app) copyWeek(w http.ResponseWriter, r *http.Request) {
	d, ok := pathDate(w, r, "/week/2026-12-07/copy")
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	view := copyDialog{From: diary.WeekOf(d), To: r.PostFormValue("to")}
	to, err := diary.ParseDate(view.To)
	switch {
	case err != nil:
		view.Problem = msg("copy.problem-no-date")
	case diary.WeekOf(to) == view.From:
		view.Problem = msg("copy.problem-same-week")
	}
	if view.Problem.Key != "" {
		render(w, r, http.StatusOK, "copy-dialog", view)
		return
	}
	view.ToWeek = diary.WeekOf(to)
	plans, err := a.Store.PlansBetween(r.Context(), view.From.Monday, view.From.Sunday())
	if err != nil {
		failed(w, r, "read the plans of the week of "+view.From.Monday.String(), err)
		return
	}
	if len(plans) == 0 {
		view.Problem = msg("copy.problem-no-plans")
		render(w, r, http.StatusOK, "copy-dialog", view)
		return
	}
	copies := diary.CopyWeek(plans, view.From, view.ToWeek)
	if err := a.Store.AddPlans(r.Context(), copies); err != nil {
		failed(w, r, "copy the plans to the week of "+view.ToWeek.Monday.String(), err)
		return
	}
	view.Copied = len(copies)
	w.Header().Set("HX-Trigger", plannedEvent)
	render(w, r, http.StatusOK, "copy-dialog", view)
}
