package web

import (
	"net/http"
	"strconv"

	"training-calendar/internal/diary"
)

// planDialog is the dialog that adds a plan, or edits, moves and deletes one.
type planDialog struct {
	ID       int64 // 0 for a new plan
	Fields   planFields
	Problems []string
	Sports   []string      // the sports Garmin has reported, offered as choices
	Matches  []matchChoice // which session completed a stored plan; none while its form has problems
}

// newPlanDialog opens the dialog for a new plan on the date the query names, or today.
func (a *app) newPlanDialog(w http.ResponseWriter, r *http.Request) {
	date := a.Clock.Today()
	if d, err := diary.ParseDate(r.URL.Query().Get("date")); err == nil {
		date = d
	}
	a.showPlanDialog(w, r, planDialog{Fields: planFields{Date: date.String()}})
}

func (a *app) addPlan(w http.ResponseWriter, r *http.Request) {
	fields := planFieldsOf(w, r)
	p, problems := fields.newPlan()
	if len(problems) > 0 {
		a.showPlanDialog(w, r, planDialog{Fields: fields, Problems: problems})
		return
	}
	if err := a.Store.AddPlans(r.Context(), []diary.Plan{p}); err != nil {
		failed(w, "add the plan", err)
		return
	}
	plansChanged(w)
}

func (a *app) editPlanDialog(w http.ResponseWriter, r *http.Request) {
	id, ok := planIDOf(w, r)
	if !ok {
		return
	}
	p, found, err := a.Store.Plan(r.Context(), id)
	if err != nil {
		failed(w, "read the plan", err)
		return
	}
	if !found {
		noSuchPlan(w)
		return
	}
	sessions, err := a.Store.ActivitiesBetween(r.Context(), p.Date, p.Date)
	if err != nil {
		failed(w, "read the sessions of "+p.Date.String(), err)
		return
	}
	a.showPlanDialog(w, r, planDialog{ID: p.ID, Fields: fieldsOfPlan(p), Matches: matchChoices(p.Match, sessions)})
}

func (a *app) savePlan(w http.ResponseWriter, r *http.Request) {
	id, ok := planIDOf(w, r)
	if !ok {
		return
	}
	fields := planFieldsOf(w, r)
	p, problems := fields.plan()
	if len(problems) > 0 {
		a.showPlanDialog(w, r, planDialog{ID: id, Fields: fields, Problems: problems})
		return
	}
	p.ID = id
	answerPlanChange(w, "save the plan")(a.Store.UpdatePlan(r.Context(), p))
}

func (a *app) movePlan(w http.ResponseWriter, r *http.Request) {
	id, ok := planIDOf(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	to, err := diary.ParseDate(r.PostFormValue("date"))
	if err != nil {
		http.Error(w, "Pick the date to move the plan to, written as YYYY-MM-DD.", http.StatusBadRequest)
		return
	}
	answerPlanChange(w, "move the plan")(a.Store.MovePlan(r.Context(), id, to))
}

func (a *app) deletePlan(w http.ResponseWriter, r *http.Request) {
	id, ok := planIDOf(w, r)
	if !ok {
		return
	}
	answerPlanChange(w, "delete the plan")(a.Store.DeletePlan(r.Context(), id))
}

// answerPlanChange returns what answers a change to one stored plan, given whether the plan
// was found and the error the change met.
func answerPlanChange(w http.ResponseWriter, what string) func(found bool, err error) {
	return func(found bool, err error) {
		switch {
		case err != nil:
			failed(w, what, err)
		case !found:
			noSuchPlan(w)
		default:
			plansChanged(w)
		}
	}
}

func (a *app) showPlanDialog(w http.ResponseWriter, r *http.Request, d planDialog) {
	sports, err := a.Store.Sports(r.Context())
	if err != nil {
		failed(w, "read the sports", err)
		return
	}
	d.Sports = sports
	render(w, http.StatusOK, "plan-dialog", d)
}

// plansChanged answers a change to the plans: the dialog empties, so it goes, and the views
// on the page that show plans load themselves again.
func plansChanged(w http.ResponseWriter) {
	w.Header().Set("HX-Trigger", plannedEvent)
	w.WriteHeader(http.StatusOK)
}

func planIDOf(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		noSuchPlan(w)
		return 0, false
	}
	return id, true
}

func noSuchPlan(w http.ResponseWriter) {
	http.Error(w, "No such planned session. Reload the page to see the plans as they are now.", http.StatusNotFound)
}

// planDate is the date a new plan in a period starts on: today when the period has it,
// otherwise the period's first day.
func planDate(first, last, today diary.Date) diary.Date {
	if today.Before(first) || last.Before(today) {
		return first
	}
	return today
}
