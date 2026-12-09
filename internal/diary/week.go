package diary

// Week is a Monday-to-Sunday week.
type Week struct {
	Monday Date
}

// WeekOf returns the week that d falls in.
func WeekOf(d Date) Week {
	back := (int(d.Weekday()) + 6) % 7 // days since Monday
	return Week{Monday: d.AddDays(-back)}
}

// Sunday returns the last day of the week.
func (w Week) Sunday() Date { return w.Monday.AddDays(6) }

// Days returns the week's dates from Monday to Sunday.
func (w Week) Days() [7]Date {
	var days [7]Date
	for i := range days {
		days[i] = w.Monday.AddDays(i)
	}
	return days
}

// Next returns the week after w.
func (w Week) Next() Week { return Week{Monday: w.Monday.AddDays(7)} }

// Prev returns the week before w.
func (w Week) Prev() Week { return Week{Monday: w.Monday.AddDays(-7)} }
