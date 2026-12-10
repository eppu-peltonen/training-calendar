package garmin_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/garmin/garmintest"
)

const fixture = "../../testdata/garmin/activities.json"

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newClient(srv *garmintest.Server, c *clock) *garmin.Client {
	return garmin.New(garmin.Config{BaseURL: srv.URL, Key: garmintest.Key, HTTP: srv.Client(), Now: c.now})
}

func day(t *testing.T, s string) diary.Date {
	t.Helper()
	d, err := diary.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestTokenIsRequestedOncePer24Hours(t *testing.T) {
	srv := garmintest.NewServer(t, garmintest.LoadActivities(t, fixture))
	c := &clock{time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)}
	client := newClient(srv, c)
	ctx := context.Background()
	fetch := func() {
		t.Helper()
		if _, err := client.Activities(ctx, day(t, "2026-11-30"), day(t, "2026-12-06")); err != nil {
			t.Fatal(err)
		}
	}

	fetch()
	c.t = c.t.Add(time.Hour)
	fetch()
	c.t = c.t.Add(22 * time.Hour)
	fetch()
	if got := srv.TokenRequests(); got != 1 {
		t.Fatalf("token requests within 24 hours = %d, want 1", got)
	}

	c.t = c.t.Add(time.Hour)
	fetch()
	if got := srv.TokenRequests(); got != 2 {
		t.Errorf("token requests after 24 hours = %d, want 2", got)
	}
}

func TestWrongKeyFailsWithAHint(t *testing.T) {
	srv := garmintest.NewServer(t, nil)
	client := garmin.New(garmin.Config{BaseURL: srv.URL, Key: "wrong", HTTP: srv.Client()})

	_, err := client.Activities(context.Background(), day(t, "2026-12-01"), day(t, "2026-12-07"))
	if err == nil {
		t.Fatal("Activities succeeded with a wrong key")
	}
	if !strings.Contains(err.Error(), "GARMIN_API_KEY") {
		t.Errorf("error does not say what to check: %v", err)
	}
}

func TestActivitiesPagesThroughTheRange(t *testing.T) {
	var many []json.RawMessage
	for i := range 250 {
		many = append(many, json.RawMessage(fmt.Sprintf(
			`{"activityId":%d,"activityType":{"typeKey":"running"},"startTimeLocal":"2026-12-01 07:00:00","startTimeGMT":"2026-12-01 05:00:00","duration":60}`,
			i+1)))
	}
	srv := garmintest.NewServer(t, many)
	client := newClient(srv, &clock{time.Now()})

	got, err := client.Activities(context.Background(), day(t, "2026-12-01"), day(t, "2026-12-01"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 250 {
		t.Errorf("got %d activities, want 250", len(got))
	}
	if got := srv.ListRequests(); got != 3 {
		t.Errorf("list requests = %d, want 3 pages", got)
	}
}

func TestActivitiesAreParsed(t *testing.T) {
	srv := garmintest.NewServer(t, garmintest.LoadActivities(t, fixture))
	client := newClient(srv, &clock{time.Now()})

	got, err := client.Activities(context.Background(), day(t, "2026-12-01"), day(t, "2026-12-06"))
	if err != nil {
		t.Fatal(err)
	}
	byID := map[int64]diary.Activity{}
	for _, a := range got {
		byID[a.ID] = a
	}
	if len(byID) != 3 {
		t.Fatalf("got %d activities from 1 to 6 December, want 3", len(byID))
	}

	abroad := byID[10000000005]
	if abroad.Sport != "running" || abroad.Duration != 30*time.Minute || abroad.Distance != 5000 {
		t.Errorf("abroad run = %+v", abroad)
	}
	if got := abroad.LocalDate().String(); got != "2026-12-06" {
		t.Errorf("abroad run's local date = %s, want 2026-12-06", got)
	}
	if _, offset := abroad.Start.Zone(); offset != -5*3600 {
		t.Errorf("abroad run's UTC offset = %d s, want -18000", offset)
	}
	if abroad.Load == nil || *abroad.Load != 61.2 || abroad.AerobicEffect == nil || *abroad.AerobicEffect != 2.9 {
		t.Errorf("abroad run's load and training effect were not read")
	}
	if len(abroad.Raw) == 0 {
		t.Error("abroad run's raw JSON was not kept")
	}

	if strength := byID[10000000003]; strength.Load != nil {
		t.Errorf("strength session has load %v, want none", *strength.Load)
	}
}

func TestActivityZoneTimesAreRead(t *testing.T) {
	srv := garmintest.NewServer(t, garmintest.LoadActivities(t, fixture))
	srv.AddActivity(json.RawMessage(`{"activityId":1,"activityType":{"typeKey":"yoga"},"startTimeLocal":"2026-12-05 07:00:00","startTimeGMT":"2026-12-05 05:00:00","duration":600}`))
	client := newClient(srv, &clock{time.Now()})

	got, err := client.Activities(context.Background(), day(t, "2026-12-04"), day(t, "2026-12-05"))
	if err != nil {
		t.Fatal(err)
	}
	byID := map[int64]diary.Activity{}
	for _, a := range got {
		byID[a.ID] = a
	}
	ski := byID[10000000004]
	want := diary.Zones{2 * time.Minute, 15 * time.Minute, 40 * time.Minute, 28 * time.Minute, 5 * time.Minute}
	if ski.Zones == nil || *ski.Zones != want {
		t.Errorf("skate ski zones = %v, want %v", ski.Zones, want)
	}
	if ski.Ascent == nil || *ski.Ascent != 210 {
		t.Errorf("skate ski ascent = %v, want 210", ski.Ascent)
	}
	if yoga := byID[1]; yoga.Zones != nil || yoga.Ascent != nil {
		t.Errorf("an activity without zone times or ascent has zones %v, ascent %v", yoga.Zones, yoga.Ascent)
	}
}

func TestDaysJoinSleepHRVAndRestingHeartRate(t *testing.T) {
	srv := garmintest.NewServer(t, nil)
	srv.SetDaily(garmintest.LoadDaily(t, "../../testdata/garmin"))
	client := newClient(srv, &clock{time.Now()})

	got, err := client.Days(context.Background(), day(t, "2026-12-03"), day(t, "2026-12-05"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d days from 3 to 5 December, want 3: %+v", len(got), got)
	}
	third := got[0]
	if third.Date.String() != "2026-12-03" || third.Sleep == nil || *third.Sleep != 7*time.Hour+45*time.Minute ||
		third.HRV == nil || *third.HRV != 63 || third.RestingHR == nil || *third.RestingHR != 46 {
		t.Errorf("3 December = %+v", third)
	}
	if fifth := got[2]; fifth.Date.String() != "2026-12-05" || fifth.Sleep != nil || fifth.HRV != nil || fifth.RestingHR != nil {
		t.Errorf("5 December, with no figures, = %+v", fifth)
	}
}

func TestDailyEntriesWithoutADateAreSkipped(t *testing.T) {
	srv := garmintest.NewServer(t, nil)
	daily := garmintest.LoadDaily(t, "../../testdata/garmin")
	undated := json.RawMessage(`{"calendarDate":""}`)
	noKey := json.RawMessage(`{}`)
	daily.Summaries = append(daily.Summaries, undated, noKey)
	daily.Sleep = append(daily.Sleep, undated, noKey)
	daily.HRV = append(daily.HRV, undated, noKey)
	srv.SetDaily(daily)
	client := newClient(srv, &clock{time.Now()})

	got, err := client.Days(context.Background(), day(t, "2026-12-03"), day(t, "2026-12-05"))
	if err != nil {
		t.Fatalf("days with undated entries: %v", err)
	}
	if len(got) != 3 {
		t.Errorf("got %d days from 3 to 5 December, want the 3 dated ones: %+v", len(got), got)
	}
}

func TestDaysGarminHasNothingForAreEmpty(t *testing.T) {
	srv := garmintest.NewServer(t, nil)
	srv.SetDaily(garmintest.LoadDaily(t, "../../testdata/garmin"))
	client := newClient(srv, &clock{time.Now()})

	got, err := client.Days(context.Background(), day(t, "2024-12-26"), day(t, "2025-01-22"))
	if err != nil {
		t.Fatalf("a range Garmin answers with 204 No Content: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("got %d days, want none: %+v", len(got), got)
	}
}

func TestHeartRateZonesAreTheGeneralSet(t *testing.T) {
	srv := garmintest.NewServer(t, nil)
	client := newClient(srv, &clock{time.Now()})
	if _, ok, err := client.HeartRateZones(context.Background()); err != nil || ok {
		t.Fatalf("no zones set: ok %v, err %v", ok, err)
	}

	srv.SetDaily(garmintest.LoadDaily(t, "../../testdata/garmin"))
	got, ok, err := client.HeartRateZones(context.Background())
	if err != nil || !ok {
		t.Fatalf("ok %v, err %v", ok, err)
	}
	want := diary.ZoneLimits{Floors: [5]int{104, 124, 145, 165, 186}, Max: 207}
	if got != want {
		t.Errorf("zones = %+v, want %+v", got, want)
	}
}
