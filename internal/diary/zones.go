package diary

import "time"

// ZoneCount is how many heart rate zones there are.
const ZoneCount = 5

// Zones is the time spent in heart rate zones 1 to 5; index 0 is zone 1.
type Zones [ZoneCount]time.Duration

// Total is the time spent in all zones together.
func (z Zones) Total() time.Duration {
	var t time.Duration
	for _, d := range z {
		t += d
	}
	return t
}

// ZoneLimits are the heart rates, in beats per minute, where zones 1 to 5 start, and the
// maximum heart rate where zone 5 ends.
type ZoneLimits struct {
	Floors [ZoneCount]int // index 0 is zone 1
	Max    int
}

// Range returns the lowest and highest heart rate of zone n, from 1 to 5.
func (l ZoneLimits) Range(n int) (low, high int) {
	low = l.Floors[n-1]
	if n == ZoneCount {
		return low, l.Max
	}
	return low, l.Floors[n] - 1
}

// Valid reports whether the zones rise from zone 1 to the maximum, as Garmin sets them.
func (l ZoneLimits) Valid() bool {
	prev := 0
	for _, f := range l.Floors {
		if f <= prev {
			return false
		}
		prev = f
	}
	return l.Max > prev
}
