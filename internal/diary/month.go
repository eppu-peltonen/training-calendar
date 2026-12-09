package diary

import (
	"fmt"
	"time"
)

const monthLayout = "2006-01"

// Month is a calendar month.
type Month struct {
	first Date
}

// MonthOf returns the month that d falls in.
func MonthOf(d Date) Month {
	y, m, _ := d.t.Date()
	return Month{first: NewDate(y, m, 1)}
}

// ParseMonth reads a month written as YYYY-MM.
func ParseMonth(s string) (Month, error) {
	t, err := time.Parse(monthLayout, s)
	if err != nil {
		return Month{}, fmt.Errorf("month %q is not YYYY-MM: %w", s, err)
	}
	return Month{first: Date{t}}, nil
}

// String writes the month as YYYY-MM.
func (m Month) String() string { return m.first.t.Format(monthLayout) }

// Format writes the month with a time package layout.
func (m Month) Format(layout string) string { return m.first.Format(layout) }

// First returns the month's first day.
func (m Month) First() Date { return m.first }

// Last returns the month's last day.
func (m Month) Last() Date { return Date{m.first.t.AddDate(0, 1, -1)} }

// Next returns the month after m.
func (m Month) Next() Month { return Month{Date{m.first.t.AddDate(0, 1, 0)}} }

// Prev returns the month before m.
func (m Month) Prev() Month { return Month{Date{m.first.t.AddDate(0, -1, 0)}} }

// Contains reports whether d is one of the month's days.
func (m Month) Contains(d Date) bool { return !d.Before(m.first) && !m.Last().Before(d) }

// Weeks returns the Monday-to-Sunday weeks the month's days fall in, in order. The first and
// last of them can start or end in the months next to it.
func (m Month) Weeks() []Week {
	var weeks []Week
	for w := WeekOf(m.first); !m.Last().Before(w.Monday); w = w.Next() {
		weeks = append(weeks, w)
	}
	return weeks
}
