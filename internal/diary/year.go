package diary

import (
	"fmt"
	"time"
)

const yearLayout = "2006"

// Year is a calendar year.
type Year struct {
	first Date
}

// YearOf returns the year that d falls in.
func YearOf(d Date) Year {
	return Year{first: NewDate(d.t.Year(), time.January, 1)}
}

// ParseYear reads a year written as YYYY.
func ParseYear(s string) (Year, error) {
	t, err := time.Parse(yearLayout, s)
	if err != nil {
		return Year{}, fmt.Errorf("year %q is not YYYY: %w", s, err)
	}
	return Year{first: Date{t}}, nil
}

// String writes the year as YYYY.
func (y Year) String() string { return y.first.t.Format(yearLayout) }

// First returns the year's first day.
func (y Year) First() Date { return y.first }

// Last returns the year's last day.
func (y Year) Last() Date { return Date{y.first.t.AddDate(1, 0, -1)} }

// Next returns the year after y.
func (y Year) Next() Year { return Year{Date{y.first.t.AddDate(1, 0, 0)}} }

// Prev returns the year before y.
func (y Year) Prev() Year { return Year{Date{y.first.t.AddDate(-1, 0, 0)}} }

// Months returns the year's months from January to December.
func (y Year) Months() [12]Month {
	var months [12]Month
	for i := range months {
		months[i] = Month{first: Date{y.first.t.AddDate(0, i, 0)}}
	}
	return months
}
