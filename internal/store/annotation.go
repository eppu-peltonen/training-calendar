package store

import "context"

// SetNote stores the user's note on activity id; ok is false when no such activity is stored.
func (s *Store) SetNote(ctx context.Context, id int64, note string) (ok bool, err error) {
	return s.updateActivity(ctx, "UPDATE activity SET note = ? WHERE garmin_id = ?", note, id)
}

// SetExcluded leaves activity id out of totals, or counts it again; ok is false when no such
// activity is stored.
func (s *Store) SetExcluded(ctx context.Context, id int64, excluded bool) (ok bool, err error) {
	return s.updateActivity(ctx, "UPDATE activity SET excluded = ? WHERE garmin_id = ?", excluded, id)
}

func (s *Store) updateActivity(ctx context.Context, query string, value any, id int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, query, value, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
