package diary

import "time"

// Day is one date's recovery figures from Garmin: the night's sleep and HRV, and the resting
// heart rate. Each figure is nil when Garmin has none for the date.
type Day struct {
	Date      Date
	Sleep     *time.Duration
	HRV       *float64 // milliseconds, the night's average
	RestingHR *float64 // beats per minute
}
