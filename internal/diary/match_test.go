package diary_test

import (
	"testing"
	"time"

	"training-calendar/internal/diary"
)

var (
	matchDay = diary.NewDate(2026, time.December, 8)
	dayAfter = diary.NewDate(2026, time.December, 9)
)

func activityAt(id int64, sport string, d diary.Date, duration time.Duration) diary.Activity {
	midnight, err := time.ParseInLocation(time.DateOnly, d.String(), time.FixedZone("", 2*3600))
	if err != nil {
		panic(err)
	}
	return diary.Activity{ID: id, Sport: sport, Start: midnight.Add(7 * time.Hour), Duration: duration}
}

func planAt(id int64, sport string, d diary.Date, duration time.Duration) diary.Plan {
	return diary.Plan{ID: id, Sport: sport, Date: d, Title: sport, Duration: duration}
}

// doneBy returns the ID of the activity that completed each plan, 0 for none.
func doneBy(statuses []diary.PlanStatus) []int64 {
	ids := make([]int64, len(statuses))
	for i, s := range statuses {
		if s.Activity != nil {
			ids[i] = s.Activity.ID
		}
	}
	return ids
}

func wantDoneBy(t *testing.T, statuses []diary.PlanStatus, want ...int64) {
	t.Helper()
	got := doneBy(statuses)
	if len(got) != len(want) {
		t.Fatalf("%d statuses, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("plan %d done by %d, want %d", i, got[i], want[i])
		}
	}
}

func TestPlanIsDoneByTheActivityOfItsSportOnItsDay(t *testing.T) {
	run := activityAt(1, "running", matchDay, 50*time.Minute)

	got := diary.MatchPlans([]diary.Plan{planAt(1, "running", matchDay, time.Hour)}, []diary.Activity{run}, dayAfter)

	if got[0].State != diary.PlanDone || !got[0].Done() || got[0].Activity == nil || got[0].Activity.ID != 1 {
		t.Errorf("status = %+v, want done by activity 1", got[0])
	}
}

func TestClosestDurationWinsAmongSeveralActivities(t *testing.T) {
	activities := []diary.Activity{
		activityAt(1, "running", matchDay, 20*time.Minute),
		activityAt(2, "running", matchDay, 70*time.Minute),
		activityAt(3, "running", matchDay, 2*time.Hour),
	}

	got := diary.MatchPlans([]diary.Plan{planAt(1, "running", matchDay, time.Hour)}, activities, dayAfter)

	wantDoneBy(t, got, 2)
}

func TestEachActivityCompletesOnePlan(t *testing.T) {
	plans := []diary.Plan{
		planAt(1, "running", matchDay, 30*time.Minute),
		planAt(2, "running", matchDay, 90*time.Minute),
		planAt(3, "running", matchDay, 60*time.Minute),
	}
	activities := []diary.Activity{
		activityAt(1, "running", matchDay, 85*time.Minute),
		activityAt(2, "running", matchDay, 35*time.Minute),
	}

	got := diary.MatchPlans(plans, activities, dayAfter)

	wantDoneBy(t, got, 2, 1, 0)
	if !got[2].Missed() {
		t.Errorf("the plan left over is %v, want missed", got[2].State)
	}
}

func TestActivityOfAnotherSportOrDayDoesNotCompleteAPlan(t *testing.T) {
	activities := []diary.Activity{
		activityAt(1, "cycling", matchDay, time.Hour),
		activityAt(2, "running", dayAfter, time.Hour),
	}

	got := diary.MatchPlans([]diary.Plan{planAt(1, "running", matchDay, time.Hour)}, activities, dayAfter)

	wantDoneBy(t, got, 0)
	if got[0].State != diary.PlanMissed {
		t.Errorf("state = %v, want missed", got[0].State)
	}
}

func TestPlanWithNoActivityIsMissedOnlyOnceItsDayHasPassed(t *testing.T) {
	plans := []diary.Plan{
		planAt(1, "running", matchDay, time.Hour),
		planAt(2, "running", dayAfter, time.Hour),
		planAt(3, "running", dayAfter.AddDays(1), time.Hour),
	}

	got := diary.MatchPlans(plans, nil, dayAfter)

	want := []diary.PlanState{diary.PlanMissed, diary.PlanAhead, diary.PlanAhead}
	for i := range want {
		if got[i].State != want[i] {
			t.Errorf("plan %d is %v, want %v", i, got[i].State, want[i])
		}
	}
}

func TestChosenActivityOverridesTheRule(t *testing.T) {
	activities := []diary.Activity{
		activityAt(1, "running", matchDay, time.Hour),
		activityAt(2, "strength_training", matchDay, 20*time.Minute),
	}
	chosen := planAt(1, "running", matchDay, time.Hour)
	chosen.Match = diary.Match{Kind: diary.MatchChosen, Activity: 2}
	auto := planAt(2, "strength_training", matchDay, 20*time.Minute)

	got := diary.MatchPlans([]diary.Plan{chosen, auto}, activities, dayAfter)

	// The chosen activity is taken, so the plan the rule would give it to is missed.
	wantDoneBy(t, got, 2, 0)
}

func TestChosenActivityOnAnotherDayDoesNotCount(t *testing.T) {
	p := planAt(1, "running", matchDay, time.Hour)
	p.Match = diary.Match{Kind: diary.MatchChosen, Activity: 1}

	got := diary.MatchPlans([]diary.Plan{p}, []diary.Activity{activityAt(1, "running", dayAfter, time.Hour)}, dayAfter)

	wantDoneBy(t, got, 0)
}

func TestRemovedMatchLeavesThePlanUndone(t *testing.T) {
	p := planAt(1, "running", matchDay, time.Hour)
	p.Match = diary.Match{Kind: diary.MatchNone}

	got := diary.MatchPlans([]diary.Plan{p}, []diary.Activity{activityAt(1, "running", matchDay, time.Hour)}, dayAfter)

	wantDoneBy(t, got, 0)
	if !got[0].Missed() {
		t.Errorf("state = %v, want missed", got[0].State)
	}
}

func TestTallyCountsMissedPlansAsPlanned(t *testing.T) {
	week := diary.WeekOf(matchDay)
	plans := []diary.Plan{
		planAt(1, "running", matchDay, time.Hour),
		planAt(2, "cycling", matchDay, time.Hour),
		planAt(3, "running", matchDay.AddDays(-1), time.Hour),
		planAt(4, "running", week.Next().Monday, time.Hour),
	}
	activities := []diary.Activity{
		activityAt(1, "running", matchDay, time.Hour),
		activityAt(2, "running", matchDay.AddDays(-1), 40*time.Minute),
	}

	got := diary.TallyBetween(diary.MatchPlans(plans, activities, dayAfter), week.Monday, week.Sunday())

	if got != (diary.PlanTally{Done: 2, Planned: 3}) {
		t.Errorf("tally = %+v, want 2 done of 3", got)
	}
}
