package diary

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// Totals are the summed figures of a set of activities.
type Totals struct {
	Sessions int
	Duration time.Duration
	Distance float64 // metres
	Calories float64 // kilocalories
	Zones    Zones   // of the activities whose time in zones Garmin recorded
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
		if a.Zones != nil {
			for i, d := range a.Zones {
				t.Zones[i] += d
			}
		}
	}
	return t
}

// SportTotals are the totals of one sport's activities.
type SportTotals struct {
	Sport string
	Totals
}

// BySport splits the totals of the activities by sport, the sport with the most time first.
// Excluded activities are left out, so the parts add up to Sum of the same activities.
func BySport(activities []Activity) []SportTotals {
	groups := map[string][]Activity{}
	for _, a := range activities {
		if !a.Excluded {
			groups[a.Sport] = append(groups[a.Sport], a)
		}
	}
	parts := make([]SportTotals, 0, len(groups))
	for sport, list := range groups {
		parts = append(parts, SportTotals{Sport: sport, Totals: Sum(list)})
	}
	slices.SortFunc(parts, func(a, b SportTotals) int {
		if c := cmp.Compare(b.Duration, a.Duration); c != 0 {
			return c
		}
		return strings.Compare(a.Sport, b.Sport)
	})
	return parts
}

// Between returns the activities filed under the dates from one to another, both included, in
// the order they came.
func Between(activities []Activity, from, to Date) []Activity {
	var in []Activity
	for _, a := range activities {
		if d := a.LocalDate(); !d.Before(from) && !to.Before(d) {
			in = append(in, a)
		}
	}
	return in
}
