package web_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"training-calendar/internal/auth"
	"training-calendar/internal/diary"
)

// post sends form to path the way htmx does, logged in, and returns the answer.
func (a testApp) post(t *testing.T, path string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	session := a.logIn(t)
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.AddCookie(session)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	req.Header.Set("X-CSRF-Token", auth.Token(session.Value).CSRF())
	return a.do(req)
}

func wantAll(t *testing.T, page, body string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(body, want) {
			t.Errorf("%s lacks %q:\n%s", page, want, body)
		}
	}
}

func TestDayShowsItsSessionsAndNight(t *testing.T) {
	body := syncedApp(t, diary.NewDate(2026, time.December, 8)).get(t, "/day/2026-12-04")

	wantAll(t, "the day", body,
		"Friday 4 December 2026",
		`href="/activity/10000000004">Skate Skiing</a>`,
		// 164 against the average of 74, 112.5 and 164 is 1.4 times it.
		`aria-label="Effort 4 of 5, from load against the 90-day average"`,
		`<dd id="day-sleep">6:45</dd>`,
		`<dd id="day-resting-hr">48 bpm</dd>`,
		`<dd id="day-hrv"><span class="missing">Missing</span></dd>`,
	)
	if strings.Contains(body, "Strength") {
		t.Error("the day shows a session from another day")
	}
}

func TestDayWithoutDataMarksItMissing(t *testing.T) {
	body := syncedApp(t, diary.NewDate(2026, time.December, 8)).get(t, "/day/2026-12-08")

	wantAll(t, "an empty day", body,
		"No sessions on this day.",
		`<dd id="day-sleep"><span class="missing">Missing</span></dd>`,
		`<dd id="day-resting-hr"><span class="missing">Missing</span></dd>`,
	)
}

func TestSessionShowsEveryField(t *testing.T) {
	body := syncedApp(t, diary.NewDate(2026, time.December, 8)).get(t, "/activity/10000000002")

	wantAll(t, "the Helsinki run", body,
		`<dd id="sport">running</dd>`,
		`<dd id="start">Mon 30 Nov 2026 07:00</dd>`,
		`<dd id="duration">1:00</dd>`,
		`<dd id="distance">10.00 km</dd>`,
		`<dd id="avg-hr">151 bpm</dd>`,
		`<dd id="max-hr">171 bpm</dd>`,
		`<dt>Pace</dt><dd id="rate">6:00 /km</dd>`,
		`<dd id="ascent">64 m</dd>`,
		`<dd id="calories">700 kcal</dd>`,
		`<dd id="aerobic-effect">3.3</dd>`,
		`<dd id="anaerobic-effect">0.7</dd>`,
		`from load against the 90-day average`,
		`aria-label="Zone 3, 145–164 bpm" title="145–164 bpm">3</span>`,
		`<span class="zone__time" id="zone-3">0:33</span>`,
		`name="note"`, `role="switch"`,
	)
}

func TestSessionMarksMissingFields(t *testing.T) {
	body := syncedApp(t, diary.NewDate(2026, time.December, 8)).get(t, "/activity/10000000003")

	wantAll(t, "the strength session", body,
		`<dd id="distance"><span class="missing">Missing</span></dd>`,
		`<dd id="rate"><span class="missing">Missing</span></dd>`,
		`<dd id="ascent"><span class="missing">Missing</span></dd>`,
		`aria-label="Effort 1 of 5, from aerobic training effect"`, // it has no load
	)
}

func TestUnknownSessionIsNotFound(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))
	req := httptest.NewRequest(http.MethodGet, "/activity/42", nil)
	req.AddCookie(app.logIn(t))
	if rec := app.do(req); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Go back to the week") {
		t.Errorf("GET /activity/42: status %d: %s", rec.Code, rec.Body)
	}
}

func TestNoteSurvivesAReload(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))

	rec := app.post(t, "/activity/10000000004/note", url.Values{"note": {"  Wax was <slow> on the climbs.  "}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Saved") {
		t.Fatalf("saving the note: status %d:\n%s", rec.Code, rec.Body)
	}

	body := app.get(t, "/activity/10000000004")
	wantAll(t, "the reloaded session", body, `placeholder=" ">Wax was &lt;slow&gt; on the climbs.</textarea>`)
	if strings.Contains(body, "Saved") {
		t.Error("a reloaded page says Saved")
	}
	app.syncNow(t)
	wantAll(t, "the session after a sync", app.get(t, "/activity/10000000004"), "Wax was &lt;slow&gt; on the climbs.")
}

func TestTooLongNoteIsRefusedWithWhatToDo(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))

	rec := app.post(t, "/activity/10000000004/note", url.Values{"note": {strings.Repeat("ä", 4001)}})
	if !strings.Contains(rec.Body.String(), "shorten it to 4000") {
		t.Errorf("a 4001-character note: status %d:\n%s", rec.Code, rec.Body)
	}
	if strings.Contains(app.get(t, "/activity/10000000004"), "ää") {
		t.Error("the too-long note was saved")
	}
}

func TestExcludedSessionLeavesTotalsButStillShows(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))

	rec := app.post(t, "/activity/10000000004/excluded", url.Values{"excluded": {"on"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), " checked>") {
		t.Fatalf("switching exclusion on: status %d:\n%s", rec.Code, rec.Body)
	}

	week := app.get(t, "/")
	wantAll(t, "the week", week,
		`<span id="total-sessions">3</span>`,
		`<dd id="total-duration">2:15</dd>`,
		`<dd id="total-distance">15.00<span class="totals__unit">km</span></dd>`,
		`<dd id="total-calories">1300<span class="totals__unit">kcal</span></dd>`,
		`<span class="chip">Excluded</span> skate_skiing_ws`,
	)
	wantAll(t, "the session", app.get(t, "/activity/10000000004"), `name="excluded" checked>`)
	wantAll(t, "the day", app.get(t, "/day/2026-12-04"), `<span class="chip">Excluded</span>`)

	if rec := app.post(t, "/activity/10000000004/excluded", url.Values{}); strings.Contains(rec.Body.String(), "checked") {
		t.Errorf("switching exclusion off:\n%s", rec.Body)
	}
	wantAll(t, "the week", app.get(t, "/"), `<span id="total-sessions">4</span>`)
}

func TestNoteAndExclusionNeedTheCSRFToken(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))
	session := app.logIn(t)
	for _, path := range []string{"/activity/10000000004/note", "/activity/10000000004/excluded"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("note=x&excluded=on"))
		req.AddCookie(session)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if rec := app.do(req); rec.Code != http.StatusForbidden {
			t.Errorf("POST %s without CSRF: status %d, want 403", path, rec.Code)
		}
	}
}
