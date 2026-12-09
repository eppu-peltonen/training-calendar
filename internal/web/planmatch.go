package web

import (
	"net/http"
	"strconv"

	"training-calendar/internal/diary"
)

// What the plan dialog's match field posts, besides the ID of a session of the plan's day.
const (
	matchAutoValue = "auto"
	matchNoneValue = "none"
)

// matchChoice is one of the answers the plan dialog offers to which session completed it.
type matchChoice struct {
	Value    string // what the form posts
	Label    string
	Selected bool
}

// matchChoices offers the rule, each of the sessions of the plan's day and no session, with
// the plan's own match selected.
func matchChoices(m diary.Match, sessions []diary.Activity) []matchChoice {
	choices := []matchChoice{{Value: matchAutoValue, Label: "Match automatically", Selected: m.Kind == diary.MatchAuto}}
	for _, a := range sessions {
		choices = append(choices, matchChoice{
			Value:    strconv.FormatInt(a.ID, 10),
			Label:    a.Start.Format("15:04") + " " + a.Name + " · " + hoursMinutes(a.Duration),
			Selected: m.Kind == diary.MatchChosen && m.Activity == a.ID,
		})
	}
	return append(choices, matchChoice{Value: matchNoneValue, Label: "Not done", Selected: m.Kind == diary.MatchNone})
}

// matchOfChoice reads the match the form posted; ok is false when it is none of the choices
// matchChoices offers for the sessions.
func matchOfChoice(value string, sessions []diary.Activity) (m diary.Match, ok bool) {
	switch value {
	case matchAutoValue:
		return diary.Match{Kind: diary.MatchAuto}, true
	case matchNoneValue:
		return diary.Match{Kind: diary.MatchNone}, true
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return m, false
	}
	for _, a := range sessions {
		if a.ID == id {
			return diary.Match{Kind: diary.MatchChosen, Activity: id}, true
		}
	}
	return m, false
}

// setPlanMatch records which session completed a plan, as the user says.
func (a *app) setPlanMatch(w http.ResponseWriter, r *http.Request) {
	id, ok := planIDOf(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	value := r.PostFormValue("match")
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
	m, ok := matchOfChoice(value, sessions)
	if !ok {
		http.Error(w, "Pick one of the sessions of the plan's day, automatic or not done. Reload the page to see the sessions as they are now.", http.StatusBadRequest)
		return
	}
	answerPlanChange(w, "match the plan")(a.Store.SetPlanMatch(r.Context(), id, m))
}
