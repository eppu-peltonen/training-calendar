package web

import (
	"fmt"
	"html/template"
	"math"
	"time"

	"training-calendar/internal/diary"
)

// formats are the template functions that write figures for people.
var formats = template.FuncMap{
	"hm":      hoursMinutes,
	"km":      kilometres,
	"kcal":    func(c float64) string { return fmt.Sprintf("%.0f", c) },
	"when":    func(t time.Time) string { return t.Format("Mon 2 Jan 15:04") },
	"whole":   func(f float64) string { return fmt.Sprintf("%.0f", f) },
	"tenths":  func(f float64) string { return fmt.Sprintf("%.1f", f) },
	"rate":    rate,
	"dots":    dots,
	"source":  effortSource,
	"sport":   styleOf,
	"week":    weekName,
	"month":   monthName,
	"synced":  func() string { return syncedEvent },
	"planned": func() string { return plannedEvent },
}

// weekName names a week by its first and last day.
func weekName(w diary.Week) string {
	return "Week " + w.Monday.Format("2 Jan") + " – " + w.Sunday().Format("2 Jan 2006")
}

// monthName names a month.
func monthName(m diary.Month) string { return m.Format("January 2006") }

// effortSource says what an effort mark comes from, or "" when the session has no mark.
func effortSource(e diary.Effort) string {
	switch e.Source {
	case diary.EffortFromLoad:
		return "from load against the 90-day average"
	case diary.EffortFromAerobicEffect:
		return "from aerobic training effect"
	default:
		return ""
	}
}

// hoursMinutes writes a duration as h:mm, rounded to the minute.
func hoursMinutes(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	return fmt.Sprintf("%d:%02d", m/60, m%60)
}

// minutesSeconds writes a duration as m:ss, rounded to the second.
func minutesSeconds(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// kilometres writes metres as kilometres with two decimals.
func kilometres(m float64) string {
	return fmt.Sprintf("%.2f", math.Round(m/10)/100)
}

// rate writes the session's pace or speed, whichever its sport reads in, or "" when it has no
// distance.
func rate(a diary.Activity) string {
	speed, ok := a.Speed()
	if !ok {
		return ""
	}
	if a.ShowsPace() {
		return minutesSeconds(time.Duration(float64(time.Second)*1000/speed)) + " /km"
	}
	return fmt.Sprintf("%.1f km/h", speed*3.6)
}

// dots says for each of the mark's dots whether it is filled.
func dots(e diary.Effort) []bool {
	filled := make([]bool, diary.MaxDots)
	for i := range min(e.Dots, diary.MaxDots) {
		filled[i] = true
	}
	return filled
}
