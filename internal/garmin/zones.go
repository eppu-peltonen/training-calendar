package garmin

import (
	"context"
	"fmt"

	"training-calendar/internal/diary"
)

const (
	zonesPath = "/biometric-service/heartRateZones/v2"
	// allSports is the sport of the zone set Garmin applies when a sport has none of its own.
	allSports = "DEFAULT"
)

// wireZones is one sport's heart rate zones; docs/garmin-fields.md records the shape as an
// assumption still to confirm.
type wireZones struct {
	Sport      string `json:"sport"`
	Zone1Floor int    `json:"zone1Floor"`
	Zone2Floor int    `json:"zone2Floor"`
	Zone3Floor int    `json:"zone3Floor"`
	Zone4Floor int    `json:"zone4Floor"`
	Zone5Floor int    `json:"zone5Floor"`
	MaxHR      int    `json:"maxHeartRateUsed"`
}

// HeartRateZones returns the heart rate zone limits Garmin uses for all sports; ok is false
// when Garmin has none.
func (c *Client) HeartRateZones(ctx context.Context) (limits diary.ZoneLimits, ok bool, err error) {
	var sets []wireZones
	if err := c.get(ctx, zonesPath, &sets); err != nil {
		return diary.ZoneLimits{}, false, err
	}
	s, ok := generalZones(sets)
	if !ok {
		return diary.ZoneLimits{}, false, nil
	}
	limits = diary.ZoneLimits{
		Floors: [diary.ZoneCount]int{s.Zone1Floor, s.Zone2Floor, s.Zone3Floor, s.Zone4Floor, s.Zone5Floor},
		Max:    s.MaxHR,
	}
	if !limits.Valid() {
		return diary.ZoneLimits{}, false, fmt.Errorf("garmin's %s heart rate zones %v up to %d do not rise; check them in Garmin Connect's settings", s.Sport, limits.Floors, limits.Max)
	}
	return limits, true, nil
}

// generalZones picks the zone set for all sports, or the first set when none is marked so.
func generalZones(sets []wireZones) (wireZones, bool) {
	for _, s := range sets {
		if s.Sport == allSports {
			return s, true
		}
	}
	if len(sets) == 0 {
		return wireZones{}, false
	}
	return sets[0], true
}
