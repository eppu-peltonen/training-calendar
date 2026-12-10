package garmin

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"time"

	"training-calendar/internal/diary"
)

const (
	summariesPath = "/usersummary-service/v2/dailysummaries"
	sleepPath     = "/sleep-service/sleep/dailySleepSummariesByDate"
	hrvPath       = "/hrv-service/hrv/daily/" // followed by {start}/{end}
)

// The parts of the daily answers the app reads, as docs/garmin-fields.md records them from
// the real API.
type (
	wireSummaries struct {
		Data []struct {
			CalendarDate string `json:"calendarDate"`
			HeartRate    struct {
				RestingValue *float64 `json:"restingValue"`
			} `json:"heartRate"`
		} `json:"data"`
	}
	wireSleep struct {
		CalendarDate     string   `json:"calendarDate"`
		SleepTimeSeconds *float64 `json:"sleepTimeSeconds"`
	}
	wireHRV struct {
		Summaries []struct {
			CalendarDate string   `json:"calendarDate"`
			LastNightAvg *float64 `json:"lastNightAvg"`
		} `json:"hrvSummaries"`
	}
)

// Days returns sleep, HRV and resting heart rate from one date to another, both included, for
// the dates Garmin has any of them, in date order.
func (c *Client) Days(ctx context.Context, from, to diary.Date) ([]diary.Day, error) {
	q := "?" + url.Values{"startDate": {from.String()}, "endDate": {to.String()}}.Encode()
	var (
		summaries wireSummaries
		sleep     []wireSleep
		hrv       wireHRV
	)
	if err := c.get(ctx, summariesPath+q, &summaries); err != nil {
		return nil, err
	}
	if err := c.get(ctx, sleepPath+q, &sleep); err != nil {
		return nil, err
	}
	if err := c.get(ctx, hrvPath+from.String()+"/"+to.String(), &hrv); err != nil {
		return nil, err
	}
	days := dayset{}
	for _, s := range summaries.Data {
		if err := days.set(s.CalendarDate, func(d *diary.Day) { d.RestingHR = s.HeartRate.RestingValue }); err != nil {
			return nil, err
		}
	}
	for _, s := range sleep {
		if err := days.set(s.CalendarDate, func(d *diary.Day) { d.Sleep = durationOf(s.SleepTimeSeconds) }); err != nil {
			return nil, err
		}
	}
	for _, s := range hrv.Summaries {
		if err := days.set(s.CalendarDate, func(d *diary.Day) { d.HRV = s.LastNightAvg }); err != nil {
			return nil, err
		}
	}
	return days.sorted(), nil
}

// dayset gathers the daily answers by date.
type dayset map[string]*diary.Day

// set applies fill to the day calendarDate names. Garmin answers some days in a range, mostly
// older ones with nothing recorded, with an entry whose calendarDate is empty; such an entry
// names no day and is skipped.
func (s dayset) set(calendarDate string, fill func(*diary.Day)) error {
	if calendarDate == "" {
		return nil
	}
	d, ok := s[calendarDate]
	if !ok {
		date, err := diary.ParseDate(calendarDate)
		if err != nil {
			return fmt.Errorf("garmin's daily data: %w; save the response to testdata/ and adjust the parser", err)
		}
		d = &diary.Day{Date: date}
		s[calendarDate] = d
	}
	fill(d)
	return nil
}

func (s dayset) sorted() []diary.Day {
	list := make([]diary.Day, 0, len(s))
	for _, d := range s {
		list = append(list, *d)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Date.Before(list[j].Date) })
	return list
}

func durationOf(s *float64) *time.Duration {
	if s == nil {
		return nil
	}
	d := seconds(*s)
	return &d
}
