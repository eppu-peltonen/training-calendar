package store

import (
	"context"
	"time"
)

// CreateSession keeps a login under id until expires.
func (s *Store) CreateSession(ctx context.Context, id string, expires time.Time) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO session (id, expires_at) VALUES (?, ?)", id, utc(expires))
	return err
}

// SessionValid reports whether a login is kept under id and has not expired at now.
func (s *Store) SessionValid(ctx context.Context, id string, now time.Time) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM session WHERE id = ? AND expires_at > ?)", id, utc(now)).Scan(&n)
	return n == 1, err
}

// EndSession forgets the login kept under id; it is not an error when there is none.
func (s *Store) EndSession(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM session WHERE id = ?", id)
	return err
}

// utc writes t as RFC 3339 in UTC, so that stored times sort as text.
func utc(t time.Time) string { return t.UTC().Format(time.RFC3339) }
