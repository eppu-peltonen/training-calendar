package diary

import "time"

// Totals are the summed figures of a set of activities.
type Totals struct {
	Sessions int
	Duration time.Duration
	Distance float64 // metres
	Calories float64 // kilocalories
}

// Sum adds up the activities, leaving out the excluded ones.
func Sum(activities []Activity) Totals {
	var t Totals
	for _, a := range activities {
		if a.Excluded {
			continue
		}
		t.Sessions++
		t.Duration += a.Duration
		t.Distance += a.Distance
		t.Calories += a.Calories
	}
	return t
}
