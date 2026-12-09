package store_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"training-calendar/internal/diary"
	"training-calendar/internal/store"
)

var planDay = diary.NewDate(2026, time.December, 8)

func storedPlan(t *testing.T, s *store.Store) diary.Plan {
	t.Helper()
	plans, err := s.PlansBetween(context.Background(), planDay, planDay)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 {
		t.Fatalf("%d plans stored on %s, want 1", len(plans), planDay)
	}
	return plans[0]
}

func TestChosenMatchSurvivesAResync(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	start := time.Date(2026, time.December, 8, 7, 0, 0, 0, time.UTC)
	activities := []diary.Activity{
		{ID: 1, Sport: "running", Name: "Run", Start: start, Duration: time.Hour, Raw: []byte("{}")},
		{ID: 2, Sport: "walking", Name: "Walk", Start: start.Add(3 * time.Hour), Duration: 20 * time.Minute, Raw: []byte("{}")},
	}
	if err := s.SaveActivities(ctx, activities); err != nil {
		t.Fatal(err)
	}
	if err := s.AddPlans(ctx, []diary.Plan{{Date: planDay, Sport: "running", Title: "Easy", Duration: time.Hour}}); err != nil {
		t.Fatal(err)
	}
	id := storedPlan(t, s).ID
	if ok, err := s.SetPlanMatch(ctx, id, diary.Match{Kind: diary.MatchChosen, Activity: 2}); !ok || err != nil {
		t.Fatalf("SetPlanMatch = %v, %v", ok, err)
	}

	activities[1].Name = "Walk, renamed in Garmin"
	if err := s.SaveActivities(ctx, activities); err != nil { // what the next sync does
		t.Fatal(err)
	}

	p := storedPlan(t, s)
	if p.Match != (diary.Match{Kind: diary.MatchChosen, Activity: 2}) {
		t.Fatalf("match after a resync = %+v, want activity 2 chosen", p.Match)
	}
	synced, err := s.ActivitiesBetween(ctx, planDay, planDay)
	if err != nil {
		t.Fatal(err)
	}
	got := diary.MatchPlans([]diary.Plan{p}, synced, planDay.AddDays(1))
	if !got[0].Done() || got[0].Activity.ID != 2 {
		t.Errorf("status after a resync = %+v, want done by activity 2", got[0])
	}
}

func TestRemovedMatchIsKeptUntilThePlanMoves(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	ctx := context.Background()
	if err := s.AddPlans(ctx, []diary.Plan{{Date: planDay, Sport: "running", Title: "Easy", Duration: time.Hour}}); err != nil {
		t.Fatal(err)
	}
	id := storedPlan(t, s).ID

	if ok, err := s.SetPlanMatch(ctx, id, diary.Match{Kind: diary.MatchNone}); !ok || err != nil {
		t.Fatalf("SetPlanMatch = %v, %v", ok, err)
	}
	if m := storedPlan(t, s).Match; m.Kind != diary.MatchNone {
		t.Errorf("match = %+v, want none", m)
	}

	if ok, err := s.MovePlan(ctx, id, planDay.AddDays(1)); !ok || err != nil {
		t.Fatalf("MovePlan = %v, %v", ok, err)
	}
	if p, _, err := s.Plan(ctx, id); err != nil || p.Match != (diary.Match{}) {
		t.Errorf("moved plan's match = %+v, %v; want automatic", p.Match, err)
	}
	if ok, err := s.SetPlanMatch(ctx, id+1, diary.Match{}); ok || err != nil {
		t.Errorf("SetPlanMatch on no plan = %v, %v; want not found", ok, err)
	}
}
