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
