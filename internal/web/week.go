package web

import (
	"net/http"

	"training-calendar/internal/diary"
)

type weekView struct {
	Week       diary.Week
	Days       [7]stripDay
	Activities []diary.Activity
	Plans      []diary.PlanStatus
	PlanDate   diary.Date // the date a new plan starts on
	Totals     periodTotals
	Zones      []zoneRow
}

// stripDay is a day in the strip at the top of the week.
type stripDay struct {
	Date    diary.Date
	Trained bool // it has sessions, counted or not
	Today   bool
}

func (a *app) thisWeekPage(w http.ResponseWriter, r *http.Request) {
	a.showWeek(w, r, diary.WeekOf(a.Clock.Today()))
}

func (a *app) weekPage(w http.ResponseWriter, r *http.Request) {
	if d, ok := pathDate(w, r, "/week/2026-12-07"); ok {
		a.showWeek(w, r, diary.WeekOf(d))
	}
}

func (a *app) showWeek(w http.ResponseWriter, r *http.Request, week diary.Week) {
	list, err := a.Store.ActivitiesBetween(r.Context(), week.Monday, week.Sunday())
	if err != nil {
		failed(w, r, "read the week of "+week.Monday.String(), err)
		return
	}
	plans, err := a.Store.PlansBetween(r.Context(), week.Monday, week.Sunday())
	if err != nil {
		failed(w, r, "read the plans of the week of "+week.Monday.String(), err)
		return
	}
	a.showPeriod(w, r, toWeek, weekViewOf(week, a.Clock.Today(), list, plans))
}

// weekViewOf lays out the week from its activities and plans.
func weekViewOf(week diary.Week, today diary.Date, list []diary.Activity, plans []diary.Plan) weekView {
	totals := diary.Sum(list)
	statuses := diary.MatchPlans(plans, list, today)
	tally := diary.TallyBetween(statuses, week.Monday, week.Sunday())
	view := weekView{
		Week: week, Activities: list, Plans: statuses, PlanDate: planDate(week.Monday, week.Sunday(), today),
		Totals: periodTotals{Totals: totals, Plans: &tally}, Zones: zoneRows(&totals.Zones, nil),
	}
	for i, d := range week.Days() {
		view.Days[i] = stripDay{Date: d, Trained: len(diary.Between(list, d, d)) > 0, Today: d == today}
	}
	return view
}

func (a *app) weekSports(w http.ResponseWriter, r *http.Request) {
	d, ok := pathDate(w, r, "/week/2026-12-07/sports")
	if !ok {
		return
	}
	week := diary.WeekOf(d)
	list, err := a.Store.ActivitiesBetween(r.Context(), week.Monday, week.Sunday())
	if err != nil {
		failed(w, r, "read the week of "+week.Monday.String(), err)
		return
	}
	view := sportsViewOf(list)
	view.Week = &week
	render(w, r, http.StatusOK, "sports-sheet", view)
}
