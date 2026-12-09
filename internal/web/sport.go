package web

import (
	"hash/fnv"
	"strings"

	"training-calendar/internal/diary"
)

// sportColours is how many sport colours the stylesheet defines, as the classes sport-0 to
// sport-11, each an M3 tonal colour of its own hue.
const sportColours = 12

// icon is a Material Symbols icon a sport is drawn with; the sport-icon template draws each.
type icon string

const (
	iconRun      icon = "run"
	iconWalk     icon = "walk"
	iconBike     icon = "bike"
	iconSki      icon = "ski"
	iconStrength icon = "strength"
	iconOther    icon = "other"
)

// iconWords pair parts of Garmin's sport keys with the icon those sports get; the first that
// the key contains wins, and a sport with none gets iconOther.
var iconWords = []struct {
	word string
	icon icon
}{
	{"skiing", iconSki},
	{"running", iconRun},
	{"walking", iconWalk},
	{"hiking", iconWalk},
	{"cycling", iconBike},
	{"biking", iconBike},
	{"strength", iconStrength},
}

// sportStyle is how a sport is drawn.
type sportStyle struct {
	Colour int // the stylesheet's class sport-<Colour>
	Icon   icon
}

// styleOf decides how sport is drawn. Its colour comes from a hash of Garmin's sport key, so
// every sport Garmin reports, new ones too, keeps the same colour without a list to update.
func styleOf(sport string) sportStyle {
	h := fnv.New32a()
	_, _ = h.Write([]byte(sport)) // a hash.Hash never fails to write
	s := sportStyle{Colour: int(h.Sum32() % sportColours), Icon: iconOther}
	for _, w := range iconWords {
		if strings.Contains(sport, w.word) {
			s.Icon = w.icon
			break
		}
	}
	return s
}

// sportsView is the per-sport breakdown of a period's totals, shown in a bottom sheet. The
// period is a week or a month: one of Week and Month is set.
type sportsView struct {
	Week   *diary.Week
	Month  *diary.Month
	Sports []diary.SportTotals
	Totals diary.Totals
}

func sportsViewOf(list []diary.Activity) sportsView {
	return sportsView{Sports: diary.BySport(list), Totals: diary.Sum(list)}
}
