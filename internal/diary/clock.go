package diary

import "time"

// Clock tells the time where the user lives. Its Now comes from the caller (time.Now in the
// app, a fixed time in tests), so the diary still reads no clock itself.
type Clock struct {
	Now  func() time.Time
	Home *time.Location
}

// Today is the date where the user lives.
func (c Clock) Today() Date { return DateOf(c.Now().In(c.Home)) }
