package garminsync

import (
	"time"

	"training-calendar/internal/diary"
	"training-calendar/internal/store"
)

// keyWarningDays is how many days before the Garmin key expires the app starts warning.
const keyWarningDays = 14

// Health is what the app tells the user about syncing.
type Health struct {
	LastSuccess time.Time // zero before the first successful sync
	// Failure is why the latest sync failed, and FailedAt when it started; Failure is "" when
	// the latest sync succeeded.
	Failure  string
	FailedAt time.Time
	// KeyExpires is when the Garmin key expires (the zero Date when unknown), and KeyDaysLeft
	// how many days from today that is; negative once it has expired.
	KeyExpires  diary.Date
	KeyDaysLeft int
	KeyWarning  bool // the key expires within keyWarningDays or has expired
}

// HealthOf decides what to tell the user about syncing on today.
func HealthOf(st store.SyncState, today diary.Date) Health {
	h := Health{LastSuccess: st.LastSuccess, KeyExpires: st.KeyExpires}
	if st.LastError != "" {
		h.Failure, h.FailedAt = st.LastError, st.LastAttempt
	}
	if !st.KeyExpires.IsZero() {
		h.KeyDaysLeft = today.DaysUntil(st.KeyExpires)
		h.KeyWarning = h.KeyDaysLeft <= keyWarningDays
	}
	return h
}
