package web

import (
	"net/http"

	"training-calendar/internal/diary"
	"training-calendar/internal/garminsync"
)

// destination is a top-level view the navigation bar leads to. Its value names the view's
// templates: "<destination>.html" is the whole page, and for the views of a period
// "<destination>-period" is the fragment htmx swaps in when moving to another period.
type destination string

const (
	toWeek     destination = "week"
	toMonth    destination = "month"
	toYear     destination = "year"
	toSettings destination = "settings"
)

// navBar is what the navigation bar shows: the view that is open, and the periods the others
// open to.
type navBar struct {
	At        destination
	ThisMonth diary.Month
	ThisYear  diary.Year
}

// page is a whole top-level page: the sync status, the navigation bar, and the period it shows.
type page struct {
	navBar
	Health garminsync.Health
	CSRF   string
	Period any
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
		render(w, r, http.StatusOK, string(at)+"-period", period)
		return
	}
	h, err := a.health(r.Context())
	if err != nil {
		failed(w, r, "read the sync status", err)
		return
	}
	render(w, r, http.StatusOK, string(at)+".html", page{
		navBar: a.destinations(at),
		Health: h,
		CSRF:   tokenOf(r.Context()).CSRF(),
		Period: period,
	})
}

// pathDate reads the date the path names, answering the request itself when it is no date;
// example is a path that shows how to write one.
func pathDate(w http.ResponseWriter, r *http.Request, example string) (diary.Date, bool) {
	d, err := diary.ParseDate(r.PathValue("date"))
	if err != nil {
		refuse(w, r, http.StatusNotFound, msg("error.no-day", example))
		return d, false
	}
	return d, true
}

// pathMonth reads the month the path names, answering the request itself when it is no month.
func pathMonth(w http.ResponseWriter, r *http.Request) (diary.Month, bool) {
	m, err := diary.ParseMonth(r.PathValue("month"))
	if err != nil {
		refuse(w, r, http.StatusNotFound, msg("error.no-month"))
		return m, false
	}
	return m, true
}
