package web

import (
	"net/http"

	"training-calendar/internal/diary"
	"training-calendar/internal/garminsync"
)

// destination is a top-level view the navigation bar leads to. Its value names the view's
// templates: "<destination>.html" is the whole page, "<destination>-period" the fragment htmx
// swaps in when moving to another period.
type destination string

const (
	toWeek  destination = "week"
	toMonth destination = "month"
	toYear  destination = "year"
)

// page is a whole top-level page: the sync status, the navigation bar, and the period it shows.
type page struct {
	Health    garminsync.Health
	CSRF      string
	At        destination
	ThisMonth diary.Month
	ThisYear  diary.Year
	Period    any
}

// periodTotals are a period's totals for its totals card, with its plans done against planned
// when the view shows plans.
type periodTotals struct {
	diary.Totals
	Plans *diary.PlanTally // nil when the view shows no plans
}

// syncedEvent is the htmx event a sync answer fires; the period on the page listens for it and
// loads itself again, so new workouts show.
const syncedEvent = "synced"

// plannedEvent is the htmx event an answer to a change of plans fires; the views on the page
// that show plans load themselves again.
const plannedEvent = "planned"

// showPeriod answers with the period alone when htmx swaps it into the page it already has, and
// with the whole page otherwise, which includes htmx restoring history it no longer holds.
func (a *app) showPeriod(w http.ResponseWriter, r *http.Request, at destination, period any) {
	w.Header().Add("Vary", "HX-Request")
	if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-History-Restore-Request") != "true" {
		render(w, http.StatusOK, string(at)+"-period", period)
		return
	}
	h, err := a.health(r.Context())
	if err != nil {
		failed(w, "read the sync status", err)
		return
	}
	render(w, http.StatusOK, string(at)+".html", page{
		Health:    h,
		CSRF:      tokenOf(r.Context()).CSRF(),
		At:        at,
		ThisMonth: diary.MonthOf(a.Clock.Today()),
		ThisYear:  diary.YearOf(a.Clock.Today()),
		Period:    period,
	})
}

// pathDate reads the date the path names, answering the request itself when it is no date;
// example is a path that shows how to write one.
func pathDate(w http.ResponseWriter, r *http.Request, example string) (diary.Date, bool) {
	d, err := diary.ParseDate(r.PathValue("date"))
	if err != nil {
		http.Error(w, "No such day. Write the date as YYYY-MM-DD, as in "+example+".", http.StatusNotFound)
		return d, false
	}
	return d, true
}

// pathMonth reads the month the path names, answering the request itself when it is no month.
func pathMonth(w http.ResponseWriter, r *http.Request) (diary.Month, bool) {
	m, err := diary.ParseMonth(r.PathValue("month"))
	if err != nil {
		http.Error(w, "No such month. Write it as YYYY-MM, as in /month/2026-12.", http.StatusNotFound)
		return m, false
	}
	return m, true
}
