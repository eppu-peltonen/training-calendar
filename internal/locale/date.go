package locale

import (
	"strconv"
	"strings"
	"time"
)

// Day is a date, or a time on one, as time.Time and the diary's dates are.
type Day interface {
	Format(layout string) string
	Weekday() time.Weekday
}

// Style is a way of writing a date or a time.
type Style int

const (
	DayMonthYear    Style = iota // 8 Dec 2026; 8.12.2026
	DayMonth                     // 8 Dec; 8.12.
	FullDate                     // Tuesday 8 December 2026; tiistai 8.12.2026
	WeekdayDayMonth              // Tuesday 8 December; tiistai 8.12.
	ShortWeekday                 // Tue; ti
	ShortDay                     // Tue 8; ti 8.
	ShortDayMonth                // Tue 8 Dec; ti 8.12.
	DayTime                      // Tue 8 Dec 15:04; ti 8.12. klo 15.04
	DateTime                     // Tue 8 Dec 2026 15:04; ti 8.12.2026 klo 15.04
	Clock                        // 15:04; 15.04
	MonthYear                    // December 2026; joulukuu 2026
	ShortMonth                   // Dec; joulu
)

// layouts are each language's time package layouts for the styles. Finnish names its weekdays
// and months through the placeholders that finnishNames replaces, since the time package
// writes only English names.
var layouts = map[Lang]map[Style]string{
	English: {
		DayMonthYear:    "2 Jan 2006",
		DayMonth:        "2 Jan",
		FullDate:        "Monday 2 January 2006",
		WeekdayDayMonth: "Monday 2 January",
		ShortWeekday:    "Mon",
		ShortDay:        "Mon 2",
		ShortDayMonth:   "Mon 2 Jan",
		DayTime:         "Mon 2 Jan 15:04",
		DateTime:        "Mon 2 Jan 2006 15:04",
		Clock:           "15:04",
		MonthYear:       "January 2006",
		ShortMonth:      "Jan",
	},
	Finnish: {
		DayMonthYear:    "2.1.2006",
		DayMonth:        "2.1.",
		FullDate:        "{weekday} 2.1.2006",
		WeekdayDayMonth: "{weekday} 2.1.",
		ShortWeekday:    "{wd}",
		ShortDay:        "{wd} 2.",
		ShortDayMonth:   "{wd} 2.1.",
		DayTime:         "{wd} 2.1. klo 15.04",
		DateTime:        "{wd} 2.1.2006 klo 15.04",
		Clock:           "15.04",
		MonthYear:       "{month} 2006",
		ShortMonth:      "{mon}",
	},
}

// Finnish names of weekdays, from Sunday as time.Weekday counts, and of months, from January.
var (
	fiWeekdays      = [7]string{"sunnuntai", "maanantai", "tiistai", "keskiviikko", "torstai", "perjantai", "lauantai"}
	fiShortWeekdays = [7]string{"su", "ma", "ti", "ke", "to", "pe", "la"}
	fiMonths        = [12]string{"tammikuu", "helmikuu", "maaliskuu", "huhtikuu", "toukokuu", "kesäkuu",
		"heinäkuu", "elokuu", "syyskuu", "lokakuu", "marraskuu", "joulukuu"}
	fiShortMonths = [12]string{"tammi", "helmi", "maalis", "huhti", "touko", "kesä",
		"heinä", "elo", "syys", "loka", "marras", "joulu"}
)

// Date writes d in style s.
func (l Lang) Date(d Day, s Style) string {
	out := d.Format(layouts[l][s])
	if l == Finnish {
		out = finnishNames(d).Replace(out)
	}
	return out
}

// finnishNames replaces the placeholders of the Finnish layouts with d's names.
func finnishNames(d Day) *strings.Replacer {
	wd := d.Weekday()
	month, _ := strconv.Atoi(d.Format("1")) // the layout "1" writes the month's number
	m := (month + 11) % 12
	return strings.NewReplacer(
		"{weekday}", fiWeekdays[wd], "{wd}", fiShortWeekdays[wd],
		"{month}", fiMonths[m], "{mon}", fiShortMonths[m],
	)
}
