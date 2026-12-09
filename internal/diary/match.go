package diary

import (
	"cmp"
	"slices"
)

// MatchKind says who decides which activity completed a plan.
type MatchKind int

const (
	// MatchAuto lets the rule decide: an activity of the plan's sport on the plan's date, the
	// one closest in duration when there are several.
	MatchAuto MatchKind = iota
	// MatchChosen is the user's choice of an activity on the plan's date.
	MatchChosen
	// MatchNone is the user's word that no activity completed the plan.
	MatchNone
)

// Match is the user's say over which activity completed a plan.
type Match struct {
	Kind     MatchKind
	Activity int64 // the chosen activity's ID when Kind is MatchChosen; 0 otherwise
}

// PlanState is where a plan stands against what was done.
type PlanState int

const (
	// PlanAhead is a plan with no activity yet, on today or later.
	PlanAhead PlanState = iota
	// PlanDone is a plan an activity completed.
	PlanDone
	// PlanMissed is a plan on a past date that no activity completed.
	PlanMissed
)

// PlanStatus is a plan with where it stands.
type PlanStatus struct {
	Plan
	State    PlanState
	Activity *Activity // the activity that completed the plan; nil unless it is done
}

// Done reports whether an activity completed the plan.
func (s PlanStatus) Done() bool { return s.State == PlanDone }

// Missed reports whether the plan's date has passed with no activity completing it.
func (s PlanStatus) Missed() bool { return s.State == PlanMissed }

// MatchPlans decides which of the activities completed each plan, and so where each plan
// stands on today. An activity completes one plan at most. A plan the user matched by hand
// keeps that match while its activity is on the plan's date. Every other plan takes an
// activity of its sport on its date that no plan has taken; the pairs closest in duration are
// matched first. The statuses come in the order of the plans.
func MatchPlans(plans []Plan, activities []Activity, today Date) []PlanStatus {
	done := make([]int, len(plans)) // the index of each plan's activity, or -1
	taken := make([]bool, len(activities))
	for i, p := range plans {
		done[i] = -1
		if j := chosen(p, activities); j >= 0 {
			done[i], taken[j] = j, true
		}
	}
	for _, c := range candidates(plans, activities) {
		if done[c.plan] < 0 && !taken[c.activity] {
			done[c.plan], taken[c.activity] = c.activity, true
		}
	}
	statuses := make([]PlanStatus, len(plans))
	for i, p := range plans {
		statuses[i] = PlanStatus{Plan: p, State: PlanAhead}
		switch {
		case done[i] >= 0:
			a := activities[done[i]]
			statuses[i].State, statuses[i].Activity = PlanDone, &a
		case p.Date.Before(today):
			statuses[i].State = PlanMissed
		}
	}
	return statuses
}

// chosen returns the index of the activity the user chose for p, or -1 when there is none on
// p's date.
func chosen(p Plan, activities []Activity) int {
	if p.Match.Kind != MatchChosen {
		return -1
	}
	return slices.IndexFunc(activities, func(a Activity) bool {
		return a.ID == p.Match.Activity && a.LocalDate() == p.Date
	})
}

// candidate is an activity that could complete a plan, by their indexes.
type candidate struct {
	plan, activity int
	gap            int64 // how far apart their durations are, in nanoseconds
}

// candidates returns the pairs the rule may match, the closest in duration first and, between
// equally close ones, in the order of the plans and then of the activities.
func candidates(plans []Plan, activities []Activity) []candidate {
	var list []candidate
	for i, p := range plans {
		if p.Match.Kind != MatchAuto {
			continue
		}
		for j, a := range activities {
			if a.Sport == p.Sport && a.LocalDate() == p.Date {
				gap := int64(a.Duration - p.Duration)
				list = append(list, candidate{plan: i, activity: j, gap: max(gap, -gap)})
			}
		}
	}
	slices.SortStableFunc(list, func(a, b candidate) int { return cmp.Compare(a.gap, b.gap) })
	return list
}

// PlanTally counts plans done against plans made, missed ones included.
type PlanTally struct {
	Done    int
	Planned int
}

// TallyBetween counts the plans filed under the dates from one to another, both included.
func TallyBetween(statuses []PlanStatus, from, to Date) PlanTally {
	var t PlanTally
	for _, s := range StatusesBetween(statuses, from, to) {
		t.Planned++
		if s.Done() {
			t.Done++
		}
	}
	return t
}

// StatusesBetween returns the plans filed under the dates from one to another, both included,
// in the order they came.
func StatusesBetween(statuses []PlanStatus, from, to Date) []PlanStatus {
	var in []PlanStatus
	for _, s := range statuses {
		if !s.Date.Before(from) && !to.Before(s.Date) {
			in = append(in, s)
		}
	}
	return in
}
