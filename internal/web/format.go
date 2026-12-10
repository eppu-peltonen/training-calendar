package web

import (
	"html/template"
	"math"
	"time"

	"training-calendar/internal/diary"
	"training-calendar/internal/locale"
)

// dateFuncs are the template functions that write a date or time in each style.
var dateFuncs = map[string]locale.Style{
	"dayMonthYear":    locale.DayMonthYear,
	"fullDate":        locale.FullDate,
	"weekdayDayMonth": locale.WeekdayDayMonth,
	"shortWeekday":    locale.ShortWeekday,
	"shortDay":        locale.ShortDay,
	"shortDayMonth":   locale.ShortDayMonth,
	"dayTime":         locale.DayTime,
	"dateTime":        locale.DateTime,
	"clock":           locale.Clock,
	"shortMonth":      locale.ShortMonth,
}

// funcsFor are the template functions that write words and figures for people, in the look's
// language, and the look itself.
func funcsFor(lk look) template.FuncMap {
	l := lk.lang
	funcs := template.FuncMap{
		"t":       func(key string, args ...any) (string, error) { return msg(key, args...).in(l) },
		"plural":  func(key string, n int, args ...any) (string, error) { return plural(key, n, args...).in(l) },
		"say":     func(m message) (string, error) { return m.in(l) },
		"lang":    l.Code,
		"theme":   func() string { return themeAttr(lk.theme) },
		"hm":      locale.HoursMinutes,
		"km":      func(m float64) string { return kilometres(l, m) },
		"kcal":    func(c float64) string { return l.Decimal(c, 0) },
		"whole":   func(f float64) string { return l.Decimal(f, 0) },
		"tenths":  func(f float64) string { return l.Decimal(f, 1) },
		"rate":    func(a diary.Activity) string { return rate(l, a) },
		"dots":    dots,
		"source":  effortSource,
		"sport":   styleOf,
		"week":    func(w diary.Week) (string, error) { return weekName(l, w) },
		"month":   func(m diary.Month) string { return l.Date(m.First(), locale.MonthYear) },
		"synced":  func() string { return syncedEvent },
		"planned": func() string { return plannedEvent },
		// csrfHeader names the header pages send the CSRF token in, so templates never spell it.
		"csrfHeader": func() string { return csrfHeader },
		"asset":      asset,
	}
	for name, style := range dateFuncs {
		funcs[name] = func(d locale.Day) string { return l.Date(d, style) }
	}
	return funcs
}

// weekName names a week by its first and last day.
func weekName(l locale.Lang, w diary.Week) (string, error) {
	return msg("week.name", l.Date(w.Monday, locale.DayMonth), l.Date(w.Sunday(), locale.DayMonthYear)).in(l)
}

// effortSource says what an effort mark comes from; the template asks only of a mark that has
// a source.
func effortSource(e diary.Effort) message {
	if e.Source == diary.EffortFromLoad {
		return msg("effort.from-load")
	}
	return msg("effort.from-aerobic-effect")
}

// kilometres writes metres as kilometres with two decimals.
func kilometres(l locale.Lang, m float64) string {
	return l.Decimal(math.Round(m/10)/100, 2)
}

// rate writes the session's pace or speed, whichever its sport reads in, or "" when it has no
// distance.
func rate(l locale.Lang, a diary.Activity) string {
	speed, ok := a.Speed()
	if !ok {
		return ""
	}
	if a.ShowsPace() {
		return locale.MinutesSeconds(time.Duration(float64(time.Second)*1000/speed)) + " /km"
	}
	return l.Decimal(speed*3.6, 1) + " km/h"
}

// dots says for each of the mark's dots whether it is filled.
func dots(e diary.Effort) []bool {
	filled := make([]bool, diary.MaxDots)
	for i := range min(e.Dots, diary.MaxDots) {
		filled[i] = true
	}
	return filled
}
