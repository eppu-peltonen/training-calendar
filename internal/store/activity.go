package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"training-calendar/internal/diary"
)

const startLayout = "2006-01-02T15:04:05"

const upsertActivity = `
INSERT INTO activity (
    garmin_id, sport, name, start_local, utc_offset_seconds, local_date,
    duration_seconds, distance_meters, calories, avg_hr, max_hr,
    aerobic_effect, anaerobic_effect, training_load, raw
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (garmin_id) DO UPDATE SET
    sport = excluded.sport,
    name = excluded.name,
    start_local = excluded.start_local,
    utc_offset_seconds = excluded.utc_offset_seconds,
    local_date = excluded.local_date,
    duration_seconds = excluded.duration_seconds,
    distance_meters = excluded.distance_meters,
    calories = excluded.calories,
    avg_hr = excluded.avg_hr,
    max_hr = excluded.max_hr,
    aerobic_effect = excluded.aerobic_effect,
    anaerobic_effect = excluded.anaerobic_effect,
    training_load = excluded.training_load,
    raw = excluded.raw`

// SaveActivities inserts the activities, or updates them when their Garmin id is already stored.
func (s *Store) SaveActivities(ctx context.Context, activities []diary.Activity) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.PrepareContext(ctx, upsertActivity)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()
	for _, a := range activities {
		_, offset := a.Start.Zone()
		_, err := stmt.ExecContext(ctx,
			a.ID, a.Sport, a.Name, a.Start.Format(startLayout), offset, a.LocalDate().String(),
			a.Duration.Seconds(), a.Distance, a.Calories, a.AvgHR, a.MaxHR,
			a.AerobicEffect, a.AnaerobicEffect, a.Load, string(a.Raw))
		if err != nil {
			return fmt.Errorf("save activity %d: %w", a.ID, err)
		}
	}
	return tx.Commit()
}

// HasActivities reports whether any activity is stored.
func (s *Store) HasActivities(ctx context.Context) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM activity)").Scan(&n)
	return n == 1, err
}

// ActivitiesBetween returns the activities filed under the dates from one to another, both
// included, in the order they started.
func (s *Store) ActivitiesBetween(ctx context.Context, from, to diary.Date) ([]diary.Activity, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT garmin_id, sport, name, start_local, utc_offset_seconds,
       duration_seconds, distance_meters, calories, avg_hr, max_hr,
       aerobic_effect, anaerobic_effect, training_load, raw
FROM activity
WHERE local_date BETWEEN ? AND ?
ORDER BY local_date, start_local, garmin_id`, from.String(), to.String())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var list []diary.Activity
	for rows.Next() {
		a, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func scanActivity(rows *sql.Rows) (diary.Activity, error) {
	var (
		a        diary.Activity
		start    string
		offset   int
		duration float64
		raw      string
	)
	err := rows.Scan(&a.ID, &a.Sport, &a.Name, &start, &offset,
		&duration, &a.Distance, &a.Calories, &a.AvgHR, &a.MaxHR,
		&a.AerobicEffect, &a.AnaerobicEffect, &a.Load, &raw)
	if err != nil {
		return a, err
	}
	a.Start, err = time.ParseInLocation(startLayout, start, time.FixedZone("", offset))
	if err != nil {
		return a, fmt.Errorf("activity %d has start time %q: %w", a.ID, start, err)
	}
	a.Duration = time.Duration(duration * float64(time.Second))
	a.Raw = []byte(raw)
	return a, nil
}
