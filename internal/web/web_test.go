package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/garmin/garmintest"
	"training-calendar/internal/garminsync"
	"training-calendar/internal/store"
	"training-calendar/internal/web"
)

// syncedApp syncs the saved Garmin fixtures into a new database and returns the app on it,
// with today as the current date.
func syncedApp(t *testing.T, today diary.Date) http.Handler {
	t.Helper()
	ctx := context.Background()
	srv := garmintest.NewServer(t, garmintest.LoadActivities(t, "../../testdata/garmin/activities.json"))
	client := garmin.New(garmin.Config{BaseURL: srv.URL, Key: garmintest.Key, HTTP: srv.Client()})
	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	syncedOn := diary.NewDate(2026, time.December, 8) // after the last fixture activity
	if _, err := garminsync.Run(ctx, client, db, syncedOn); err != nil {
		t.Fatal(err)
	}
	return web.New(db, func() diary.Date { return today })
}

func get(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d", path, rec.Code)
	}
	return rec.Body.String()
}

func TestThisWeekShowsTheFixtureWeekTotals(t *testing.T) {
	body := get(t, syncedApp(t, diary.NewDate(2026, time.December, 3)), "/")

	for _, want := range []string{
		"Week 30 Nov – 6 Dec 2026",
		`<dd id="total-sessions">4</dd>`,
		`<dd id="total-duration">3:45</dd>`,
		`<dd id="total-distance">35.50 km</dd>`,
		`<dd id="total-calories">2400 kcal</dd>`,
		"Skate Skiing",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("week page lacks %q:\n%s", want, body)
		}
	}
	for _, other := range []string{"Indoor Cycling", "Helsinki Walking"} {
		if strings.Contains(body, other) {
			t.Errorf("week page shows %q from another week", other)
		}
	}
	if strings.Contains(body, garmintest.Key) || strings.Contains(body, garmintest.Token) {
		t.Error("week page leaks the Garmin key or token")
	}
}

func TestSessionAbroadIsListedOnItsLocalDate(t *testing.T) {
	body := get(t, syncedApp(t, diary.NewDate(2026, time.December, 6)), "/")

	for _, item := range strings.Split(body, `<li class="list-item">`) {
		if strings.Contains(item, "New York Running") {
			if !strings.Contains(item, "Sun 6") || !strings.Contains(item, "23:30") {
				t.Errorf("the New York run is not listed on Sunday 6 at 23:30:\n%s", item)
			}
			return
		}
	}
	t.Errorf("the New York run is missing from its week:\n%s", body)
}

func TestStylesheetIsServed(t *testing.T) {
	css := get(t, syncedApp(t, diary.NewDate(2026, time.December, 3)), "/static/app.css")

	for _, want := range []string{"--md-sys-color-primary:", "--md-sys-typescale-body-large:", "--md-sys-shape-corner-medium:", ".card", ".list-item"} {
		if !strings.Contains(css, want) {
			t.Errorf("stylesheet lacks %s", want)
		}
	}
}
