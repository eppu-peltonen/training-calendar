package web_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"training-calendar/internal/diary"
)

// getWith fetches path logged in, with the settings cookies and headers given, and fails
// unless the answer is a whole page.
func (a testApp) getWith(t *testing.T, path string, header http.Header, cookies ...*http.Cookie) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(a.logIn(t))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	for k, v := range header {
		req.Header[k] = v
	}
	rec := a.do(req)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.HasSuffix(strings.TrimSpace(body), "</html>") {
		t.Fatalf("GET %s: status %d, or the page stops short:\n%s", path, rec.Code, body)
	}
	return body
}

// saveSettings posts the settings form and returns the cookies the answer sets.
func (a testApp) saveSettings(t *testing.T, lang, theme string) []*http.Cookie {
	t.Helper()
	rec := a.post(t, "/settings", url.Values{"lang": {lang}, "theme": {theme}})
	if rec.Code != http.StatusOK || rec.Header().Get("HX-Refresh") != "true" {
		t.Fatalf("POST /settings: status %d, HX-Refresh %q; want 200 and a reload", rec.Code, rec.Header().Get("HX-Refresh"))
	}
	return rec.Result().Cookies()
}

func TestFinnishSettingWritesTheWeekInFinnish(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	cookies := app.saveSettings(t, "fi", "system")

	week := app.getWith(t, "/", nil, cookies...)

	wantAll(t, "the week in Finnish", week,
		`<html lang="fi">`,
		"Viikko 30.11.–6.12.2026",
		`<dd id="total-distance">35,50<span class="totals__unit">km</span></dd>`,
		`<span class="day-strip__name">ma</span>`,
		`<span class="nav-bar__label">Asetukset</span>`,
	)
	if strings.Contains(week, "Totals of all sports") {
		t.Error("the Finnish week has English words in it")
	}
}

func TestEveryPageRendersInFinnish(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))
	cookies := app.saveSettings(t, "fi", "dark")

	for path, want := range map[string]string{
		"/":                     "Aika sykealueilla",
		"/month/2026-12":        "joulukuu 2026",
		"/year/2026":            "Kuukaudet",
		"/day/2026-12-04":       "perjantai 4.12.2026",
		"/activity/10000000002": `<dd id="start">ma 30.11.2026 klo 07.00</dd>`,
		"/settings":             `value="fi" checked`,
	} {
		wantAll(t, path+" in Finnish", app.getWith(t, path, nil, cookies...), `<html lang="fi" data-theme="dark">`, want)
	}
}

func TestBrowserLanguageChoosesUntilTheSettingsDo(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	finnish := http.Header{"Accept-Language": {"fi-FI,fi;q=0.9,en;q=0.8"}}

	wantAll(t, "a Finnish browser", app.getWith(t, "/", finnish), `<html lang="fi">`)
	wantAll(t, "an English browser", app.getWith(t, "/", nil), `<html lang="en">`)

	english := app.saveSettings(t, "en", "light")
	wantAll(t, "a Finnish browser set to English", app.getWith(t, "/", finnish, english...), `<html lang="en" data-theme="light">`)
}

func TestSettingsAreKeptForYears(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))

	cookies := app.saveSettings(t, "fi", "dark")

	got := make(map[string]string)
	for _, c := range cookies {
		got[c.Name] = c.Value
		if c.MaxAge < 365*24*3600 || c.Path != "/" {
			t.Errorf("settings cookie %+v, want it kept a year or more for the whole app", c)
		}
	}
	if got["lang"] != "fi" || got["theme"] != "dark" {
		t.Errorf("settings cookies = %v, want lang fi and theme dark", got)
	}
}

func TestUnknownSettingIsRefused(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))

	if rec := app.post(t, "/settings", url.Values{"lang": {"sv"}, "theme": {"dark"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("POST /settings with Swedish: status %d, want 400", rec.Code)
	}
	if rec := app.post(t, "/settings", url.Values{"lang": {"fi"}, "theme": {"pink"}}); rec.Code != http.StatusBadRequest {
		t.Errorf("POST /settings with a pink theme: status %d, want 400", rec.Code)
	}
}

func TestSettingsPageShowsTheChoicesAndIsInTheNavigationBar(t *testing.T) {
	body := syncedApp(t, diary.NewDate(2026, time.December, 3)).get(t, "/settings")

	wantAll(t, "the settings", body,
		`<a class="nav-bar__item" href="/settings" aria-current="page">`,
		`name="lang" value="en" checked`,
		`name="lang" value="fi"`,
		`name="theme" value="system" checked`,
		`name="theme" value="dark"`,
		`hx-post="/settings"`,
	)
}
