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
