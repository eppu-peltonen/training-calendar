package web

import (
	"net/http"

	"training-calendar/internal/diary"
)

type monthView struct {
	Month    diary.Month
	Totals   periodTotals // of the month's own days
	Weeks    []monthWeek
	PlanDate diary.Date // the date a new plan starts on
}

// monthWeek is a row of the month grid. Its totals cover the whole week, days in the months
// next to it included, as its cells show them.
type monthWeek struct {
	Week   diary.Week
	Days   [7]monthDay
	Totals diary.Totals
	Plans  diary.PlanTally
}

type monthDay struct {
	Date     diary.Date
	InMonth  bool
	Today    bool
	Sessions []sessionRow
	Plans    []diary.PlanStatus
}

func (a *app) monthPage(w http.ResponseWriter, r *http.Request) {
	m, ok := pathMonth(w, r)
	if !ok {
		return
	}
	weeks := m.Weeks()
	from, to := weeks[0].Monday, weeks[len(weeks)-1].Sunday()
	// The effort marks of the first week's sessions need the 90 days before them.
	history, err := a.Store.ActivitiesBetween(r.Context(), diary.EffortHistoryFrom(from), to)
	if err != nil {
		failed(w, r, "read the month "+m.String(), err)
		return
	}
	plans, err := a.Store.PlansBetween(r.Context(), from, to)
	if err != nil {
		failed(w, r, "read the plans of the month "+m.String(), err)
		return
	}
	a.showPeriod(w, r, toMonth, monthViewOf(m, a.Clock.Today(), history, plans))
}

// monthViewOf lays out the month grid from the activities up to the end of its last week, as
// far back as their effort marks need, and the plans of its weeks.
func monthViewOf(m diary.Month, today diary.Date, history []diary.Activity, plans []diary.Plan) monthView {
	statuses := diary.MatchPlans(plans, history, today)
	tally := diary.TallyBetween(statuses, m.First(), m.Last())
	view := monthView{
		Month:    m,
		Totals:   periodTotals{Totals: diary.Sum(diary.Between(history, m.First(), m.Last())), Plans: &tally},
		PlanDate: planDate(m.First(), m.Last(), today),
	}
	for _, week := range m.Weeks() {
		row := monthWeek{
			Week:   week,
			Totals: diary.Sum(diary.Between(history, week.Monday, week.Sunday())),
			Plans:  diary.TallyBetween(statuses, week.Monday, week.Sunday()),
		}
		for i, d := range week.Days() {
			cell := monthDay{Date: d, InMonth: m.Contains(d), Today: d == today, Plans: diary.StatusesBetween(statuses, d, d)}
			for _, act := range diary.Between(history, d, d) {
				cell.Sessions = append(cell.Sessions, sessionRow{Activity: act, Effort: diary.EffortOf(act, history)})
			}
			row.Days[i] = cell
		}
		view.Weeks = append(view.Weeks, row)
	}
	return view
}

func (a *app) monthSports(w http.ResponseWriter, r *http.Request) {
	m, ok := pathMonth(w, r)
	if !ok {
		return
	}
	list, err := a.Store.ActivitiesBetween(r.Context(), m.First(), m.Last())
	if err != nil {
		failed(w, r, "read the month "+m.String(), err)
		return
	}
	view := sportsViewOf(list)
	view.Month = &m
	render(w, r, http.StatusOK, "sports-sheet", view)
}
