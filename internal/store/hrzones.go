package store

import (
	"context"
	"database/sql"
	"errors"

	"training-calendar/internal/diary"
)

// SaveZoneLimits stores the heart rate zone limits, replacing the ones stored before.
func (s *Store) SaveZoneLimits(ctx context.Context, l diary.ZoneLimits) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO hr_zones (id, zone1_floor, zone2_floor, zone3_floor, zone4_floor, zone5_floor, max_hr)
VALUES (1, ?, ?, ?, ?, ?, ?)
ON CONFLICT (id) DO UPDATE SET
    zone1_floor = excluded.zone1_floor,
    zone2_floor = excluded.zone2_floor,
    zone3_floor = excluded.zone3_floor,
    zone4_floor = excluded.zone4_floor,
    zone5_floor = excluded.zone5_floor,
    max_hr = excluded.max_hr`,
		l.Floors[0], l.Floors[1], l.Floors[2], l.Floors[3], l.Floors[4], l.Max)
	return err
}

// ZoneLimits returns the stored heart rate zone limits; ok is false before any are stored.
func (s *Store) ZoneLimits(ctx context.Context) (l diary.ZoneLimits, ok bool, err error) {
	err = s.db.QueryRowContext(ctx,
		"SELECT zone1_floor, zone2_floor, zone3_floor, zone4_floor, zone5_floor, max_hr FROM hr_zones WHERE id = 1").
		Scan(&l.Floors[0], &l.Floors[1], &l.Floors[2], &l.Floors[3], &l.Floors[4], &l.Max)
	if errors.Is(err, sql.ErrNoRows) {
		return l, false, nil
	}
	return l, err == nil, err
}
