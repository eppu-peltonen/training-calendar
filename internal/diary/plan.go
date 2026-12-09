package diary

import "time"

// Plan is a session the user planned for a date.
type Plan struct {
	ID       int64 // 0 until it is stored
	Date     Date
	Sport    string // a Garmin sport key, such as "running", so it can match an activity's sport
	Title    string
	Duration time.Duration
	Distance float64 // metres; 0 when none is planned
	Notes    string
	Match    Match // the user's say over which activity completed it
}

// CopyWeek returns copies of the plans filed under week from, moved by whole weeks into week to:
// each keeps its weekday. The copies are new plans with no ID, matched automatically. Plans
// outside from are left out.
func CopyWeek(plans []Plan, from, to Week) []Plan {
	shift := from.Monday.DaysUntil(to.Monday)
	var copies []Plan
	for _, p := range plans {
		if p.Date.Before(from.Monday) || from.Sunday().Before(p.Date) {
			continue
		}
		c := p
		c.ID = 0
		c.Date = p.Date.AddDays(shift)
		c.Match = Match{}
		copies = append(copies, c)
	}
	return copies
}
