package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"training-calendar/internal/diary"
)

// SyncState is how syncing with Garmin is going.
type SyncState struct {
	LastAttempt time.Time  // zero before the first sync
	LastSuccess time.Time  // zero before the first successful sync
	LastError   string     // why the latest attempt failed; "" when it succeeded
	KeyExpires  diary.Date // when the Garmin key expires; the zero Date when unknown
}

// RecordSyncSuccess notes a sync that started at and succeeded.
func (s *Store) RecordSyncSuccess(ctx context.Context, at time.Time) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE sync_state SET last_attempt_at = ?, last_success_at = ?, last_error = '' WHERE id = 1", utc(at), utc(at))
	return err
}

// RecordSyncFailure notes a sync that started at and failed for reason.
func (s *Store) RecordSyncFailure(ctx context.Context, at time.Time, reason string) error {
	_, err := s.db.ExecContext(ctx,
		"UPDATE sync_state SET last_attempt_at = ?, last_error = ? WHERE id = 1", utc(at), reason)
	return err
}

// SetKeyExpiry notes when the Garmin key expires.
func (s *Store) SetKeyExpiry(ctx context.Context, expires diary.Date) error {
	_, err := s.db.ExecContext(ctx, "UPDATE sync_state SET key_expires = ? WHERE id = 1", expires.String())
	return err
}

// SyncState reads how syncing is going.
func (s *Store) SyncState(ctx context.Context) (SyncState, error) {
	var (
		st                    SyncState
		attempt, success, key sql.NullString
	)
	err := s.db.QueryRowContext(ctx,
		"SELECT last_attempt_at, last_success_at, last_error, key_expires FROM sync_state WHERE id = 1").
		Scan(&attempt, &success, &st.LastError, &key)
	if err != nil {
		return st, fmt.Errorf("read the sync state: %w", err)
	}
	if st.LastAttempt, err = parseUTC(attempt); err != nil {
		return st, err
	}
	if st.LastSuccess, err = parseUTC(success); err != nil {
		return st, err
	}
	if key.Valid {
		if st.KeyExpires, err = diary.ParseDate(key.String); err != nil {
			return st, fmt.Errorf("the stored key expiry: %w", err)
		}
	}
	return st, nil
}

func parseUTC(s sql.NullString) (time.Time, error) {
	if !s.Valid {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, s.String)
	if err != nil {
		return t, fmt.Errorf("the stored time %q: %w", s.String, err)
	}
	return t, nil
}
