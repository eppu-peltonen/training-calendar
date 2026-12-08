package diary

import "time"

// Activity is one completed training session as Garmin recorded it.
type Activity struct {
	ID    int64
	Sport string // Garmin's sport type key, such as "running"; Garmin adds new ones
	Name  string
	// Start is the local wall-clock start time where the session happened, in a fixed zone
	// carrying that place's UTC offset.
	Start    time.Time
	Duration time.Duration
	Distance float64 // metres
	Calories float64 // kilocalories
	AvgHR    *float64
	MaxHR    *float64
	// AerobicEffect and AnaerobicEffect are Garmin's training effect, 0 to 5.
	AerobicEffect   *float64
	AnaerobicEffect *float64
	Load            *float64 // Garmin's training load, when the activity has one
	Raw             []byte   // the activity as Garmin sent it
}

// LocalDate is the date the activity is filed under: its start date where it happened.
func (a Activity) LocalDate() Date { return DateOf(a.Start) }

// Totals are the summed figures of a set of activities.
type Totals struct {
	Sessions int
	Duration time.Duration
	Distance float64 // metres
	Calories float64 // kilocalories
}

// Sum adds up the activities.
func Sum(activities []Activity) Totals {
	var t Totals
	for _, a := range activities {
		t.Sessions++
		t.Duration += a.Duration
		t.Distance += a.Distance
		t.Calories += a.Calories
	}
	return t
}
