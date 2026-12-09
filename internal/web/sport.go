package web

import (
	"hash/fnv"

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

// kindIcons are the icons each kind of sport is drawn with; a kind not here gets iconOther.
var kindIcons = map[diary.SportKind]icon{
	diary.SportRun:      iconRun,
	diary.SportWalk:     iconWalk,
	diary.SportBike:     iconBike,
	diary.SportSki:      iconSki,
	diary.SportStrength: iconStrength,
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
	if i, ok := kindIcons[diary.KindOf(sport)]; ok {
		s.Icon = i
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
