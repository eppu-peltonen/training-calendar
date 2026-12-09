package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"training-calendar/internal/diary"
)

// selectPlan reads the columns scanPlan expects.
const selectPlan = `
SELECT id, date, sport, title, duration_seconds, distance_meters, notes, match_kind, matched_activity_id
FROM planned_session`

// matchKinds are how the match_kind column writes each kind of match.
var matchKinds = map[diary.MatchKind]string{
	diary.MatchAuto:   "auto",
	diary.MatchChosen: "chosen",
	diary.MatchNone:   "none",
}

// AddPlans stores the plans as new ones, matched automatically, all or none; their IDs and
// matches are ignored.
func (s *Store) AddPlans(ctx context.Context, plans []diary.Plan) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.PrepareContext(ctx, `
INSERT INTO planned_session (date, sport, title, duration_seconds, distance_meters, notes)
VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()
	for _, p := range plans {
		if _, err := stmt.ExecContext(ctx, p.Date.String(), p.Sport, p.Title,
			int64(p.Duration.Seconds()), distanceArg(p.Distance), p.Notes); err != nil {
			return fmt.Errorf("add the plan %q on %s: %w", p.Title, p.Date, err)
		}
	}
	return tx.Commit()
}

// UpdatePlan replaces what plan p.ID says, all but its date and its match; ok is false when no
// such plan is stored.
func (s *Store) UpdatePlan(ctx context.Context, p diary.Plan) (ok bool, err error) {
	return s.changePlan(ctx, `
UPDATE planned_session SET sport = ?, title = ?, duration_seconds = ?, distance_meters = ?, notes = ?
WHERE id = ?`, p.Sport, p.Title, int64(p.Duration.Seconds()), distanceArg(p.Distance), p.Notes, p.ID)
}

// MovePlan files plan id under another date. A match the user set was about the old date, so
// the plan goes back to being matched automatically. ok is false when no such plan is stored.
func (s *Store) MovePlan(ctx context.Context, id int64, to diary.Date) (ok bool, err error) {
	return s.changePlan(ctx, `
UPDATE planned_session SET date = ?, match_kind = 'auto', matched_activity_id = NULL
WHERE id = ?`, to.String(), id)
}

// SetPlanMatch records the user's say over which activity completed plan id. A chosen
// activity must be stored. ok is false when no such plan is stored.
func (s *Store) SetPlanMatch(ctx context.Context, id int64, m diary.Match) (ok bool, err error) {
	var activity any
	if m.Kind == diary.MatchChosen {
		activity = m.Activity
	}
	return s.changePlan(ctx,
		"UPDATE planned_session SET match_kind = ?, matched_activity_id = ? WHERE id = ?",
		matchKinds[m.Kind], activity, id)
}

// DeletePlan removes plan id; ok is false when no such plan is stored.
func (s *Store) DeletePlan(ctx context.Context, id int64) (ok bool, err error) {
	return s.changePlan(ctx, "DELETE FROM planned_session WHERE id = ?", id)
}

func (s *Store) changePlan(ctx context.Context, query string, args ...any) (bool, error) {
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// Plan returns plan id; ok is false when none is stored.
func (s *Store) Plan(ctx context.Context, id int64) (p diary.Plan, ok bool, err error) {
	p, err = scanPlan(s.db.QueryRowContext(ctx, selectPlan+" WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, false, nil
	}
	return p, err == nil, err
}

// PlansBetween returns the plans filed under the dates from one to another, both included, in
// date order and, within a date, in the order they were added.
func (s *Store) PlansBetween(ctx context.Context, from, to diary.Date) ([]diary.Plan, error) {
	rows, err := s.db.QueryContext(ctx, selectPlan+`
WHERE date BETWEEN ? AND ?
ORDER BY date, id`, from.String(), to.String())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var list []diary.Plan
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func scanPlan(r row) (diary.Plan, error) {
	var (
		p        diary.Plan
		date     string
		duration int64
		distance sql.NullFloat64
		kind     string
		activity sql.NullInt64
	)
	if err := r.Scan(&p.ID, &date, &p.Sport, &p.Title, &duration, &distance, &p.Notes, &kind, &activity); err != nil {
		return p, err
	}
	var err error
	if p.Date, err = diary.ParseDate(date); err != nil {
		return p, fmt.Errorf("plan %d: %w", p.ID, err)
	}
	if p.Match, err = matchOf(kind, activity); err != nil {
		return p, fmt.Errorf("plan %d: %w", p.ID, err)
	}
	p.Duration = time.Duration(duration) * time.Second
	p.Distance = distance.Float64
	return p, nil
}

// matchOf reads a plan's match columns. A chosen activity that is no longer stored leaves the
// plan to the matching rule again.
func matchOf(kind string, activity sql.NullInt64) (diary.Match, error) {
	for k, name := range matchKinds {
		switch {
		case name != kind:
			continue
		case k != diary.MatchChosen:
			return diary.Match{Kind: k}, nil
		case activity.Valid:
			return diary.Match{Kind: k, Activity: activity.Int64}, nil
		default:
			return diary.Match{}, nil
		}
	}
	return diary.Match{}, fmt.Errorf("match kind %q is none of auto, chosen and none; run the build that wrote it", kind)
}

// distanceArg is the distance column's value: NULL when no distance is planned.
func distanceArg(metres float64) any {
	if metres <= 0 {
		return nil
	}
	return metres
}
