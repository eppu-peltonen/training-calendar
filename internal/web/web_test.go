package web_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"training-calendar/internal/auth"
	"training-calendar/internal/diary"
	"training-calendar/internal/garmin"
	"training-calendar/internal/garmin/garmintest"
	"training-calendar/internal/garminsync"
	"training-calendar/internal/store"
	"training-calendar/internal/web"
)

const password = "a long test password for the one user"

var passwordHash = sync.OnceValue(func() auth.Hash {
	h, err := auth.NewHash(password)
	if err != nil {
		panic(err)
	}
	return h
})

type testApp struct {
	http.Handler
	garmin *garmintest.Server
	db     *store.Store
}

// syncedApp syncs the saved Garmin fixtures into a new database and returns the app on it,
// with today as the current date.
func syncedApp(t *testing.T, today diary.Date) testApp {
	t.Helper()
	ctx := context.Background()
	srv := garmintest.NewServer(t, garmintest.LoadActivities(t, "../../testdata/garmin/activities.json"))
	srv.SetDaily(garmintest.LoadDaily(t, "../../testdata/garmin"))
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
	midnight, err := time.Parse(time.DateOnly, today.String())
	if err != nil {
		t.Fatal(err)
	}
	noon := midnight.Add(12 * time.Hour)
	clock := diary.Clock{Now: func() time.Time { return noon }, Home: time.UTC}
	h := web.New(web.Config{
		Store:    db,
		Clock:    clock,
		Password: passwordHash(),
		Sync:     garminsync.NewSyncer(client, db, clock).Sync,
	})
	return testApp{Handler: h, garmin: srv, db: db}
}

func (a testApp) do(req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.ServeHTTP(rec, req)
	return rec
}

func (a testApp) tryLogin(pw string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(url.Values{"password": {pw}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return a.do(req)
}

// logIn logs in and returns the session cookie.
func (a testApp) logIn(t *testing.T) *http.Cookie {
	t.Helper()
	rec := a.tryLogin(password)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("login: status %d to %q, want a redirect to /", rec.Code, rec.Header().Get("Location"))
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == "session" {
			return c
		}
	}
	t.Fatal("login set no session cookie")
	return nil
}

// get fetches path logged in and fails unless the answer is 200.
func (a testApp) get(t *testing.T, path string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(a.logIn(t))
	rec := a.do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d", path, rec.Code)
	}
	return rec.Body.String()
}

// syncNow presses the refresh button, logged in, and returns the htmx fragment.
func (a testApp) syncNow(t *testing.T) string {
	t.Helper()
	return a.syncAnswer(t).Body.String()
}

// syncAnswer presses the refresh button, logged in, and returns the whole answer.
func (a testApp) syncAnswer(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	session := a.logIn(t)
	req := httptest.NewRequest(http.MethodPost, "/sync", nil)
	req.AddCookie(session)
	req.Header.Set("HX-Request", "true")
	req.Header.Set("X-CSRF-Token", auth.Token(session.Value).CSRF())
	rec := a.do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /sync: status %d: %s", rec.Code, rec.Body)
	}
	return rec
}

// fragment fetches path logged in, as htmx does when it swaps a part of the page.
func (a testApp) fragment(t *testing.T, path string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(a.logIn(t))
	req.Header.Set("HX-Request", "true")
	rec := a.do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("htmx GET %s: status %d", path, rec.Code)
	}
	return rec.Body.String()
}

func TestThisWeekShowsTheFixtureWeekTotals(t *testing.T) {
	body := syncedApp(t, diary.NewDate(2026, time.December, 3)).get(t, "/")

	for _, want := range []string{
		"Week 30 Nov – 6 Dec 2026",
		`<span id="total-sessions">4</span>`,
		`<dd id="total-duration">3:45</dd>`,
		`<dd id="total-distance">35.50<span class="totals__unit">km</span></dd>`,
		`<dd id="total-calories">2400<span class="totals__unit">kcal</span></dd>`,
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
	body := syncedApp(t, diary.NewDate(2026, time.December, 6)).get(t, "/")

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
	css := syncedApp(t, diary.NewDate(2026, time.December, 3)).get(t, "/static/app.css")

	for _, want := range []string{"--md-sys-color-primary:", "--md-sys-typescale-body-large:", "--md-sys-shape-corner-medium:", ".card", ".list-item", ".banner", ".button"} {
		if !strings.Contains(css, want) {
			t.Errorf("stylesheet lacks %s", want)
		}
	}
}

func TestRequestsWithoutLoginAreRefused(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))

	page := app.do(httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusSeeOther || page.Header().Get("Location") != "/login" {
		t.Errorf("GET / without login: status %d to %q, want a redirect to /login", page.Code, page.Header().Get("Location"))
	}

	fragment := httptest.NewRequest(http.MethodPost, "/sync", nil)
	fragment.Header.Set("HX-Request", "true")
	rec := app.do(fragment)
	if rec.Code != http.StatusUnauthorized || rec.Header().Get("HX-Redirect") != "/login" {
		t.Errorf("htmx POST /sync without login: status %d, HX-Redirect %q; want 401 to /login", rec.Code, rec.Header().Get("HX-Redirect"))
	}
	if app.garmin.ListRequests() != 1 {
		t.Error("a request without login started a sync")
	}

	forged := httptest.NewRequest(http.MethodGet, "/", nil)
	forged.AddCookie(&http.Cookie{Name: "session", Value: "made-up"})
	if rec := app.do(forged); rec.Code != http.StatusSeeOther {
		t.Errorf("GET / with a made-up session: status %d, want a redirect", rec.Code)
	}

	for _, open := range []string{"/login", "/static/app.css", "/static/htmx.min.js"} {
		if rec := app.do(httptest.NewRequest(http.MethodGet, open, nil)); rec.Code != http.StatusOK {
			t.Errorf("GET %s without login: status %d, want 200", open, rec.Code)
		}
	}
}

func TestLoginSetsALongLivedSessionCookie(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))

	wrong := app.tryLogin("not the password at all")
	if wrong.Code != http.StatusUnauthorized || !strings.Contains(wrong.Body.String(), "Wrong password") {
		t.Errorf("wrong password: status %d:\n%s", wrong.Code, wrong.Body)
	}
	c := app.logIn(t)
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.MaxAge < 365*24*3600 {
		t.Errorf("session cookie = %+v, want HttpOnly, SameSite=Lax and a year or more", c)
	}
}

func TestLogoutEndsTheSession(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	if body := app.get(t, "/settings"); !strings.Contains(body, `hx-post="/logout"`) {
		t.Fatalf("the settings page has no logout button:\n%s", body)
	}
	session := app.logIn(t)

	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.AddCookie(session)
	req.Header.Set("HX-Request", "true")
	req.Header.Set("X-CSRF-Token", auth.Token(session.Value).CSRF())
	rec := app.do(req)

	if rec.Code != http.StatusOK || rec.Header().Get("HX-Redirect") != "/login" {
		t.Errorf("POST /logout: status %d, HX-Redirect %q; want 200 to /login", rec.Code, rec.Header().Get("HX-Redirect"))
	}
	cleared := false
	for _, c := range rec.Result().Cookies() {
		cleared = cleared || (c.Name == "session" && c.Value == "" && c.MaxAge < 0)
	}
	if !cleared {
		t.Errorf("logout did not clear the session cookie: %v", rec.Result().Cookies())
	}
	again := httptest.NewRequest(http.MethodGet, "/", nil)
	again.AddCookie(session) // a copy of the cookie kept from before
	if rec := app.do(again); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
		t.Errorf("GET / with the ended session: status %d to %q, want a redirect to /login", rec.Code, rec.Header().Get("Location"))
	}
}

func TestLogoutNeedsTheCSRFHeader(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	session := app.logIn(t)

	forged := httptest.NewRequest(http.MethodPost, "/logout", nil)
	forged.AddCookie(session)
	if rec := app.do(forged); rec.Code != http.StatusForbidden {
		t.Errorf("POST /logout without CSRF: status %d, want 403", rec.Code)
	}
	page := httptest.NewRequest(http.MethodGet, "/", nil)
	page.AddCookie(session)
	if rec := app.do(page); rec.Code != http.StatusOK {
		t.Errorf("GET / after a refused logout: status %d, want the session kept", rec.Code)
	}
}

func TestLoginAttemptsAreLimited(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	for range 5 {
		app.tryLogin("not the password at all")
	}

	rec := app.tryLogin(password)
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "Wait 15 minutes") {
		t.Errorf("sixth attempt: status %d, want 429 with what to do:\n%s", rec.Code, rec.Body)
	}
}

func TestChangesNeedTheCSRFHeaderThePageGives(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	session := app.logIn(t)
	page := httptest.NewRequest(http.MethodGet, "/", nil)
	page.AddCookie(session)
	csrf := auth.Token(session.Value).CSRF()
	if body := app.do(page).Body.String(); !strings.Contains(body, `hx-headers='{"X-CSRF-Token": "`+csrf+`"}'`) {
		t.Errorf("the page does not give htmx the CSRF token:\n%s", body)
	}

	for _, sent := range []string{"", auth.Token("another session").CSRF()} {
		req := httptest.NewRequest(http.MethodPost, "/sync", nil)
		req.AddCookie(session)
		req.Header.Set("X-CSRF-Token", sent)
		if rec := app.do(req); rec.Code != http.StatusForbidden {
			t.Errorf("POST /sync with CSRF %q: status %d, want 403", sent, rec.Code)
		}
	}
}

func TestTemplatesDoNotSpellOutTheCSRFHeader(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("templates", "*.html"))
	if err != nil || len(files) == 0 {
		t.Fatalf("templates: %v, %v; want the page templates", files, err)
	}
	for _, name := range files {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(string(text)), "x-csrf-token") {
			t.Errorf("%s spells out the CSRF header; use the csrfHeader function or the body-open part", name)
		}
	}
}

func TestGarminFailureShowsWithItsTimeAndReason(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	app.garmin.Fail(http.StatusServiceUnavailable)

	body := app.syncNow(t)

	if !strings.Contains(body, `id="sync-failure"`) || !strings.Contains(body, "Thu 3 Dec 12:00") || !strings.Contains(body, "503") {
		t.Errorf("the status lacks the failure's time and reason:\n%s", body)
	}
	if st, err := app.db.SyncState(context.Background()); err != nil || !strings.Contains(st.LastError, "503") {
		t.Errorf("sync_state = %+v, %v; want the 503 recorded", st, err)
	}
}

func TestKeyExpiringInTenDaysShowsTheWarning(t *testing.T) {
	today := diary.NewDate(2026, time.December, 3)
	app := syncedApp(t, today)
	if err := app.db.SetKeyExpiry(context.Background(), today.AddDays(10)); err != nil {
		t.Fatal(err)
	}

	body := app.get(t, "/")

	if !strings.Contains(body, "The Garmin key expires in 10 days, on 13 Dec 2026.") {
		t.Errorf("the page lacks the key warning:\n%s", body)
	}
}

func TestOpeningTheAppSyncsAndShowsANewWorkout(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	page := app.get(t, "/")
	if !strings.Contains(page, `hx-post="/sync" hx-trigger="load"`) {
		t.Fatalf("the page does not sync when it opens:\n%s", page)
	}
	app.garmin.AddActivity(json.RawMessage(`{
		"activityId": 10000000099, "activityName": "Fresh Classic Skiing",
		"startTimeLocal": "2026-12-03 07:00:00", "startTimeGMT": "2026-12-03 05:00:00",
		"activityType": {"typeKey": "skating_ws"}, "distance": 10000.0, "duration": 3600.0, "calories": 600.0}`))

	rec := app.syncAnswer(t) // what the load trigger asks for

	// The answer fires the event the week on the page reloads itself on.
	reload := `hx-get="/week/2026-11-30" hx-trigger="synced from:body"`
	if rec.Header().Get("HX-Trigger") != "synced" || !strings.Contains(page, reload) {
		t.Errorf("the sync answer fires %q and the page lacks %q:\n%s", rec.Header().Get("HX-Trigger"), reload, page)
	}
	if body := app.fragment(t, "/week/2026-11-30"); !strings.Contains(body, "Fresh Classic Skiing") {
		t.Errorf("the reloaded week lacks the new workout:\n%s", body)
	}
	if body := rec.Body.String(); !strings.Contains(body, "Synced Thu 3 Dec 12:00") || strings.Contains(body, `id="sync-failure"`) {
		t.Errorf("the status does not show the sync:\n%s", body)
	}
}

func TestPagesLinkStaticFilesByTheirContent(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	page := app.get(t, "/")

	for _, name := range []string{"app.css", "htmx.min.js", "plans.js", "install.js"} {
		link := regexp.MustCompile(`"(/static/` + regexp.QuoteMeta(name) + `\?v=([0-9a-f]{12}))"`).FindStringSubmatch(page)
		if link == nil {
			t.Errorf("the page links %s without its version", name)
			continue
		}
		body := app.get(t, link[1])
		sum := sha256.Sum256([]byte(body))
		if want := hex.EncodeToString(sum[:6]); link[2] != want {
			t.Errorf("%s is linked as version %s, but its content hashes to %s", name, link[2], want)
		}
	}
}
