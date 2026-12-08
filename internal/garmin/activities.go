package garmin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"training-calendar/internal/diary"
)

const (
	activitiesPath = "/activitylist-service/activities/search/activities"
	// pageSize is how many activities one list request asks for.
	pageSize = 100
	// wireTimeLayout is how the activity list writes start times.
	wireTimeLayout = "2006-01-02 15:04:05"
)

// Activities returns the activities that started from one date to another, both included,
// fetching as many pages as it takes.
func (c *Client) Activities(ctx context.Context, from, to diary.Date) ([]diary.Activity, error) {
	var all []diary.Activity
	for start := 0; ; start += pageSize {
		q := url.Values{
			"startDate": {from.String()},
			"endDate":   {to.String()},
			"start":     {strconv.Itoa(start)},
			"limit":     {strconv.Itoa(pageSize)},
		}
		var page []json.RawMessage
		if err := c.get(ctx, activitiesPath+"?"+q.Encode(), &page); err != nil {
			return nil, err
		}
		for _, raw := range page {
			a, err := parseActivity(raw)
			if err != nil {
				return nil, err
			}
			all = append(all, a)
		}
		if len(page) < pageSize {
			return all, nil
		}
	}
}

// wireActivity is the part of an activity-list entry the app reads.
type wireActivity struct {
	ActivityID   int64  `json:"activityId"`
	ActivityName string `json:"activityName"`
	ActivityType struct {
		TypeKey string `json:"typeKey"`
	} `json:"activityType"`
	StartTimeLocal          string   `json:"startTimeLocal"`
	StartTimeGMT            string   `json:"startTimeGMT"`
	Duration                float64  `json:"duration"` // seconds
	Distance                float64  `json:"distance"` // metres
	Calories                float64  `json:"calories"`
	AverageHR               *float64 `json:"averageHR"`
	MaxHR                   *float64 `json:"maxHR"`
	AerobicTrainingEffect   *float64 `json:"aerobicTrainingEffect"`
	AnaerobicTrainingEffect *float64 `json:"anaerobicTrainingEffect"`
	ActivityTrainingLoad    *float64 `json:"activityTrainingLoad"`
}

func parseActivity(raw json.RawMessage) (diary.Activity, error) {
	var w wireActivity
	if err := json.Unmarshal(raw, &w); err != nil {
		return diary.Activity{}, fmt.Errorf("read a Garmin activity: %w", err)
	}
	if w.ActivityID == 0 || w.ActivityType.TypeKey == "" {
		return diary.Activity{}, fmt.Errorf("garmin activity %d lacks its id or sport type; save the response to testdata/ and adjust the parser", w.ActivityID)
	}
	start, err := localStart(w.StartTimeLocal, w.StartTimeGMT)
	if err != nil {
		return diary.Activity{}, fmt.Errorf("garmin activity %d: %w", w.ActivityID, err)
	}
	return diary.Activity{
		ID:              w.ActivityID,
		Sport:           w.ActivityType.TypeKey,
		Name:            w.ActivityName,
		Start:           start,
		Duration:        time.Duration(w.Duration * float64(time.Second)),
		Distance:        w.Distance,
		Calories:        w.Calories,
		AvgHR:           w.AverageHR,
		MaxHR:           w.MaxHR,
		AerobicEffect:   w.AerobicTrainingEffect,
		AnaerobicEffect: w.AnaerobicTrainingEffect,
		Load:            w.ActivityTrainingLoad,
		Raw:             append([]byte(nil), raw...),
	}, nil
}

// localStart joins Garmin's local and UTC start times into the local wall-clock time in a
// zone that carries the place's UTC offset.
func localStart(local, gmt string) (time.Time, error) {
	l, err := time.Parse(wireTimeLayout, local)
	if err != nil {
		return time.Time{}, fmt.Errorf("local start time %q: %w", local, err)
	}
	g, err := time.Parse(wireTimeLayout, gmt)
	if err != nil {
		return time.Time{}, fmt.Errorf("UTC start time %q: %w", gmt, err)
	}
	offset := int(l.Sub(g) / time.Second)
	return g.In(time.FixedZone("", offset)), nil
}
