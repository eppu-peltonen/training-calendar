package diary

import "math"

// EffortSource is what an effort mark was worked out from.
type EffortSource int

const (
	// EffortUnknown means the session has neither load nor training effect, so it has no mark.
	EffortUnknown EffortSource = iota
	// EffortFromLoad compares the session's load with the 90-day average load, as Polar does.
	EffortFromLoad
	// EffortFromAerobicEffect maps Garmin's aerobic training effect, 0 to 5, straight to dots.
	EffortFromAerobicEffect
)

// MaxDots is how many dots an effort mark has.
const MaxDots = 5

// effortDays is how many days, the session's date included, the average load is taken over.
const effortDays = 90

// loadBands are the upper limits of a session's load as a share of the 90-day average for one
// to four dots; anything higher is five.
var loadBands = [MaxDots - 1]float64{0.6, 0.9, 1.2, 1.6}

// Effort is a session's effort mark: Dots out of MaxDots, and where they came from.
type Effort struct {
	Dots   int
	Source EffortSource
}

// EffortHistoryFrom is the first date whose activities the effort marks of sessions on d need.
func EffortHistoryFrom(d Date) Date { return d.AddDays(-(effortDays - 1)) }

// EffortOf decides a's effort mark. history holds the activities its 90-day average load is
// taken from; activities outside the 90 days up to a's date and excluded ones are ignored.
// With no load or no average to compare with, the mark comes from aerobic training effect.
func EffortOf(a Activity, history []Activity) Effort {
	if a.Load != nil {
		if avg, ok := averageLoad(history, a.LocalDate()); ok {
			return Effort{Dots: loadDots(*a.Load / avg), Source: EffortFromLoad}
		}
	}
	if a.AerobicEffect != nil {
		dots := int(math.Round(*a.AerobicEffect))
		return Effort{Dots: min(max(dots, 0), MaxDots), Source: EffortFromAerobicEffect}
	}
	return Effort{}
}

// averageLoad is the mean load of the counted activities in the effortDays up to on.
func averageLoad(history []Activity, on Date) (float64, bool) {
	from := EffortHistoryFrom(on)
	var sum float64
	var n int
	for _, h := range history {
		d := h.LocalDate()
		if h.Excluded || h.Load == nil || d.Before(from) || on.Before(d) {
			continue
		}
		sum += *h.Load
		n++
	}
	if n == 0 || sum <= 0 {
		return 0, false
	}
	return sum / float64(n), true
}

func loadDots(share float64) int {
	for i, limit := range loadBands {
		if share < limit {
			return i + 1
		}
	}
	return MaxDots
}
