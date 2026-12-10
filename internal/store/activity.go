package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"training-calendar/internal/diary"
)

const startLayout = "2006-01-02T15:04:05"

// upsertActivity writes what Garmin sent. It leaves the note and excluded columns alone, so a
// sync keeps what the user set.
const upsertActivity = `
INSERT INTO activity (
    garmin_id, sport, name, start_local, utc_offset_seconds, local_date,
    duration_seconds, distance_meters, calories, avg_hr, max_hr, ascent_meters,
    aerobic_effect, anaerobic_effect, training_load, raw,
    zone1_seconds, zone2_seconds, zone3_seconds, zone4_seconds, zone5_seconds
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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
    ascent_meters = excluded.ascent_meters,
    aerobic_effect = excluded.aerobic_effect,
    anaerobic_effect = excluded.anaerobic_effect,
    training_load = excluded.training_load,
    raw = excluded.raw,
    zone1_seconds = excluded.zone1_seconds,
    zone2_seconds = excluded.zone2_seconds,
    zone3_seconds = excluded.zone3_seconds,
    zone4_seconds = excluded.zone4_seconds,
    zone5_seconds = excluded.zone5_seconds`

// selectActivity reads the columns scanActivity expects.
const selectActivity = `
SELECT garmin_id, sport, name, start_local, utc_offset_seconds,
       duration_seconds, distance_meters, calories, avg_hr, max_hr, ascent_meters,
       aerobic_effect, anaerobic_effect, training_load, raw,
       zone1_seconds, zone2_seconds, zone3_seconds, zone4_seconds, zone5_seconds,
       note, excluded
FROM activity`

// SaveActivities inserts the activities, or updates them when their Garmin id is already stored.
// It keeps the note and the exclusion already stored for an activity.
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
		args := []any{
			a.ID, a.Sport, a.Name, a.Start.Format(startLayout), offset, a.LocalDate().String(),
			a.Duration.Seconds(), a.Distance, a.Calories, a.AvgHR, a.MaxHR, a.Ascent,
			a.AerobicEffect, a.AnaerobicEffect, a.Load, string(a.Raw),
		}
		if _, err := stmt.ExecContext(ctx, append(args, zoneArgs(a.Zones)...)...); err != nil {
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

// OldestActivity is the earliest date an activity is filed under; ok is false when none is
// stored.
func (s *Store) OldestActivity(ctx context.Context) (oldest diary.Date, ok bool, err error) {
	return oldestDate(ctx, s.db, "SELECT min(local_date) FROM activity")
}

// Sports returns the sport keys of the stored activities, each once, in alphabetical order.
func (s *Store) Sports(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT DISTINCT sport FROM activity ORDER BY sport")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var list []string
	for rows.Next() {
		var sport string
		if err := rows.Scan(&sport); err != nil {
			return nil, err
		}
		list = append(list, sport)
	}
	return list, rows.Err()
}

// ActivitiesBetween returns the activities filed under the dates from one to another, both
// included, in the order they started.
func (s *Store) ActivitiesBetween(ctx context.Context, from, to diary.Date) ([]diary.Activity, error) {
	rows, err := s.db.QueryContext(ctx, selectActivity+`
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

// Activity returns the activity with Garmin id id; ok is false when none is stored.
func (s *Store) Activity(ctx context.Context, id int64) (a diary.Activity, ok bool, err error) {
	a, err = scanActivity(s.db.QueryRowContext(ctx, selectActivity+" WHERE garmin_id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return a, false, nil
	}
	return a, err == nil, err
}

// row is what both *sql.Row and *sql.Rows can do.
type row interface {
	Scan(dest ...any) error
}

func scanActivity(r row) (diary.Activity, error) {
	var (
		a        diary.Activity
		start    string
		offset   int
		duration float64
		raw      string
		zones    [diary.ZoneCount]sql.NullFloat64
	)
	err := r.Scan(&a.ID, &a.Sport, &a.Name, &start, &offset,
		&duration, &a.Distance, &a.Calories, &a.AvgHR, &a.MaxHR, &a.Ascent,
		&a.AerobicEffect, &a.AnaerobicEffect, &a.Load, &raw,
		&zones[0], &zones[1], &zones[2], &zones[3], &zones[4],
		&a.Note, &a.Excluded)
	if err != nil {
		return a, err
	}
	a.Start, err = time.ParseInLocation(startLayout, start, time.FixedZone("", offset))
	if err != nil {
		return a, fmt.Errorf("activity %d has start time %q: %w", a.ID, start, err)
	}
	a.Duration = seconds(duration)
	a.Raw = []byte(raw)
	a.Zones = zonesOf(zones)
	return a, nil
}

// zoneArgs are the zone columns' values: all NULL when the zones are unknown.
func zoneArgs(z *diary.Zones) []any {
	args := make([]any, diary.ZoneCount)
	if z != nil {
		for i, d := range z {
			args[i] = d.Seconds()
		}
	}
	return args
}

func zonesOf(cols [diary.ZoneCount]sql.NullFloat64) *diary.Zones {
	if !cols[0].Valid {
		return nil
	}
	var z diary.Zones
	for i, c := range cols {
		z[i] = seconds(c.Float64)
	}
	return &z
}

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }
