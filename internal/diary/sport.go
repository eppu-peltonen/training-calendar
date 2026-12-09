package diary

import "strings"

// SportKind is the kind of sport a Garmin sport key names, the closed set the app treats
// alike however many keys Garmin sends.
type SportKind int

// The kinds of sport. SportOther is every sport the app has no kind for.
const (
	SportOther SportKind = iota
	SportRun
	SportWalk
	SportBike
	SportSki
	SportStrength
)

// kindWords pair parts of Garmin's sport keys with the kind those sports are; the first that
// the key contains wins, so a skiing key is ski even when it names a sport on foot too.
var kindWords = []struct {
	word string
	kind SportKind
}{
	{"skiing", SportSki},
	{"running", SportRun},
	{"walking", SportWalk},
	{"hiking", SportWalk},
	{"cycling", SportBike},
	{"biking", SportBike},
	{"strength", SportStrength},
}

// KindOf decides what kind of sport Garmin's sport key, such as "trail_running", names.
func KindOf(sport string) SportKind {
	for _, w := range kindWords {
		if strings.Contains(sport, w.word) {
			return w.kind
		}
	}
	return SportOther
}
