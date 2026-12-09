package diary

import (
	"strings"
	"time"
)

// Activity is one completed training session as Garmin recorded it, with the user's own note
// and choice to leave it out of totals.
type Activity struct {
	ID    int64
	Sport string // Garmin's sport type key, such as "running"; Garmin adds new ones
	Name  string
	// Start is the local wall-clock start time where the session happened, in a fixed zone
	// carrying that place's UTC offset.
	Start    time.Time
	Duration time.Duration
	Distance float64 // metres; 0 when the session has none
	Calories float64 // kilocalories
	AvgHR    *float64
	MaxHR    *float64
	Ascent   *float64 // metres climbed, when Garmin recorded it
	Zones    *Zones   // time in heart rate zones, when Garmin recorded it
	// AerobicEffect and AnaerobicEffect are Garmin's training effect, 0 to 5.
	AerobicEffect   *float64
	AnaerobicEffect *float64
	Load            *float64 // Garmin's training load, when the activity has one
	Raw             []byte   // the activity as Garmin sent it

	// Note and Excluded belong to the app, not to Garmin: a sync leaves them as they are.
	Note     string
	Excluded bool // left out of totals, though still shown
}

// LocalDate is the date the activity is filed under: its start date where it happened.
func (a Activity) LocalDate() Date { return DateOf(a.Start) }

// Speed is the average speed over the whole session in metres per second; ok is false when
// the session has no distance.
func (a Activity) Speed() (speed float64, ok bool) {
	if a.Distance <= 0 || a.Duration <= 0 {
		return 0, false
	}
	return a.Distance / a.Duration.Seconds(), true
}

// footSports are the parts of Garmin's sport keys for sports done on foot.
var footSports = []string{"running", "walking", "hiking"}

// ShowsPace reports whether the session's speed reads as pace, time per kilometre, as it
// does on foot, rather than as kilometres per hour.
func (a Activity) ShowsPace() bool {
	for _, s := range footSports {
		if strings.Contains(a.Sport, s) {
			return true
		}
	}
	return false
}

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
