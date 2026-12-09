package diary_test

import (
	"testing"
	"time"

	"training-calendar/internal/diary"
)

func TestCopyWeekShiftsEveryPlanByWholeWeeks(t *testing.T) {
	from := diary.WeekOf(diary.NewDate(2026, time.December, 9))
	to := diary.WeekOf(diary.NewDate(2027, time.January, 1)) // three weeks on, across the year
	plans := []diary.Plan{
		{ID: 1, Date: diary.NewDate(2026, time.December, 7), Sport: "running", Title: "Easy", Duration: time.Hour, Distance: 10000, Notes: "flat"},
		{ID: 2, Date: diary.NewDate(2026, time.December, 13), Sport: "strength_training", Title: "Gym", Duration: 45 * time.Minute},
		{ID: 3, Date: diary.NewDate(2026, time.December, 14), Sport: "running", Title: "Next week's"},
	}

	got := diary.CopyWeek(plans, from, to)

	want := []diary.Plan{
		{Date: diary.NewDate(2026, time.December, 28), Sport: "running", Title: "Easy", Duration: time.Hour, Distance: 10000, Notes: "flat"},
		{Date: diary.NewDate(2027, time.January, 3), Sport: "strength_training", Title: "Gym", Duration: 45 * time.Minute},
	}
	if len(got) != len(want) {
		t.Fatalf("CopyWeek gave %d plans, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("copy %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if plans[0].ID != 1 || plans[0].Date != diary.NewDate(2026, time.December, 7) {
		t.Errorf("CopyWeek changed the original: %+v", plans[0])
	}
}

func TestCopyWeekBackwards(t *testing.T) {
	from := diary.WeekOf(diary.NewDate(2026, time.December, 9))
	got := diary.CopyWeek([]diary.Plan{{Date: diary.NewDate(2026, time.December, 10)}}, from, from.Prev())
	if len(got) != 1 || got[0].Date != diary.NewDate(2026, time.December, 3) {
		t.Errorf("copying a week back gave %+v, want the plan on 3 December", got)
	}
}
