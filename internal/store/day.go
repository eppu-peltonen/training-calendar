package store

import (
	"context"
	"database/sql"
	"fmt"

	"training-calendar/internal/diary"
)

const upsertDay = `
INSERT INTO day (date, sleep_seconds, hrv_ms, resting_hr) VALUES (?, ?, ?, ?)
ON CONFLICT (date) DO UPDATE SET
    sleep_seconds = excluded.sleep_seconds,
    hrv_ms = excluded.hrv_ms,
    resting_hr = excluded.resting_hr`

// SaveDays inserts the days, or replaces the figures of dates already stored.
func (s *Store) SaveDays(ctx context.Context, days []diary.Day) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.PrepareContext(ctx, upsertDay)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()
	for _, d := range days {
		var sleep *float64
		if d.Sleep != nil {
			s := d.Sleep.Seconds()
			sleep = &s
		}
		if _, err := stmt.ExecContext(ctx, d.Date.String(), sleep, d.HRV, d.RestingHR); err != nil {
			return fmt.Errorf("save day %s: %w", d.Date, err)
		}
	}
	return tx.Commit()
}

// DaysBetween returns the stored days from one date to another, both included, in date order.
func (s *Store) DaysBetween(ctx context.Context, from, to diary.Date) ([]diary.Day, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT date, sleep_seconds, hrv_ms, resting_hr FROM day WHERE date BETWEEN ? AND ? ORDER BY date",
		from.String(), to.String())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var list []diary.Day
	for rows.Next() {
		var (
			d     diary.Day
			date  string
			sleep sql.NullFloat64
		)
		if err := rows.Scan(&date, &sleep, &d.HRV, &d.RestingHR); err != nil {
			return nil, err
		}
		if d.Date, err = diary.ParseDate(date); err != nil {
			return nil, fmt.Errorf("a stored day: %w", err)
		}
		if sleep.Valid {
			slept := seconds(sleep.Float64)
			d.Sleep = &slept
		}
		list = append(list, d)
	}
	return list, rows.Err()
}
