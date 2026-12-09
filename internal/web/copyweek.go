package web

import (
	"net/http"

	"training-calendar/internal/diary"
)

// copyDialog is the dialog that copies a week's plans to another week. Copied is how many it
// copied, once it has.
type copyDialog struct {
	From    diary.Week
	To      string // a day of the week to copy to, as the user wrote it
	Problem string
	Copied  int
	ToWeek  diary.Week
}

func (a *app) copyWeekDialog(w http.ResponseWriter, r *http.Request) {
	if d, ok := pathDate(w, r, "/week/2026-12-07/copy"); ok {
		from := diary.WeekOf(d)
		render(w, http.StatusOK, "copy-dialog", copyDialog{From: from, To: from.Next().Monday.String()})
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
		view.Problem = "Pick a day in the week to copy the plans to."
	case diary.WeekOf(to) == view.From:
		view.Problem = "Pick a day in another week; the plans are in this one already."
	}
	if view.Problem != "" {
		render(w, http.StatusOK, "copy-dialog", view)
		return
	}
	view.ToWeek = diary.WeekOf(to)
	plans, err := a.Store.PlansBetween(r.Context(), view.From.Monday, view.From.Sunday())
	if err != nil {
		failed(w, "read the plans of "+weekName(view.From), err)
		return
	}
	if len(plans) == 0 {
		view.Problem = "This week has no plans to copy. Add plans to it first."
		render(w, http.StatusOK, "copy-dialog", view)
		return
	}
	copies := diary.CopyWeek(plans, view.From, view.ToWeek)
	if err := a.Store.AddPlans(r.Context(), copies); err != nil {
		failed(w, "copy the plans to "+weekName(view.ToWeek), err)
		return
	}
	view.Copied = len(copies)
	w.Header().Set("HX-Trigger", plannedEvent)
	render(w, http.StatusOK, "copy-dialog", view)
}
