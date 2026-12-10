package web_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"training-calendar/internal/diary"
)

// monthFigures are the figures a month's row of the year shows.
func monthFigures(month, duration, distance string, sessions int) []string {
	return []string{
		fmt.Sprintf(`<span id="month-%s-duration">%s</span>`, month, duration),
		fmt.Sprintf(`<span id="month-%s-distance">%s km</span>`, month, distance),
		fmt.Sprintf(`<span id="month-%s-sessions">%d</span>`, month, sessions),
	}
}

func TestYearShowsTwelveMonthlyTotals(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))

	body := app.get(t, "/year/2026")

	wantAll(t, "the year", body, "<h1>2026</h1>",
		`hx-get="/year/2025"`, `hx-get="/year/2027"`,
		`<span id="total-sessions">6</span>`, `<dd id="total-duration">5:15</dd>`, `<dd id="total-distance">38.70<span class="totals__unit">km</span></dd>`,
		`<a class="nav-bar__item" href="/year/2026" aria-current="page">`,
	)
	// November: the cycling and the run of the 30th. December: strength, skiing, the New York
	// run on its local date, and the walk.
	wantAll(t, "the year", body, monthFigures("2026-11", "1:50", "10.00", 2)...)
	wantAll(t, "the year", body, monthFigures("2026-12", "3:25", "28.70", 4)...)
	wantAll(t, "the year", body, monthFigures("2026-01", "0:00", "0.00", 0)...)
	if n := strings.Count(body, `<li class="year-month`); n != 12 {
		t.Errorf("the year has %d months, want 12", n)
	}
	// The bars measure time against the longest month: 110 of December's 205 minutes.
	november := body[strings.Index(body, `href="/month/2026-11"`):]
	wantAll(t, "November", november[:strings.Index(november, "</li>")], `style="width: 54%"`, `hx-get="/month/2026-11/sports" hx-target="#sheet"`)
	december := body[strings.Index(body, `href="/month/2026-12"`):]
	wantAll(t, "December", december[:strings.Index(december, "</li>")], `style="width: 100%"`)
	wantAll(t, "the year", body, `<li class="year-month year-month--current">`+"\n"+`<a class="year-month__link" href="/month/2026-12"`)
}

func TestYearLeavesOutExcludedSessions(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))
	if ok, err := app.db.SetExcluded(context.Background(), 10000000004, true); err != nil || !ok {
		t.Fatalf("exclude the skiing: %v, %v", ok, err)
	}

	body := app.get(t, "/year/2026")

	wantAll(t, "the year without the skiing", body, monthFigures("2026-12", "1:55", "8.20", 3)...)
	wantAll(t, "the year without the skiing", body, `<span id="total-sessions">5</span>`)
}

func TestYearBreakdownAddsUpToEachMonth(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))
	year := app.get(t, "/year/2026")

	for _, m := range []struct {
		month, line string
		figures     []string
	}{
		{"2026-11", "2 sessions · 1:50 · 10.00 km · 1220 kcal", monthFigures("2026-11", "1:50", "10.00", 2)},
		{"2026-12", "4 sessions · 3:25 · 28.70 km · 1880 kcal", monthFigures("2026-12", "3:25", "28.70", 4)},
	} {
		wantAll(t, "the year", year, m.figures...)
		sheet := app.fragment(t, "/month/"+m.month+"/sports")
		wantAll(t, m.month+" by sport", sheet, `id="sports-total">All sports: `+m.line+"</p>")
	}
}

func TestMovingBetweenYearsSwapsTheFragment(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))

	body := app.fragment(t, "/year/2025")

	wantAll(t, "the year fragment", body, `<div id="period"`, "<h1>2025</h1>",
		`href="/year/2024" hx-get="/year/2024" hx-target="#period" hx-swap="outerHTML show:window:top" hx-push-url="true"`,
		`<a class="year-month__link" href="/month/2025-01"`,
	)
	if strings.Contains(body, "<html") || strings.Contains(body, "year-month--current") {
		t.Errorf("the fragment of another year has the whole page or a current month:\n%s", body)
	}
}

func TestUnknownYearIsNotFound(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))
	req := httptest.NewRequest(http.MethodGet, "/year/26", nil)
	req.AddCookie(app.logIn(t))
	if rec := app.do(req); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "YYYY") {
		t.Errorf("GET /year/26: status %d: %s", rec.Code, rec.Body)
	}
}
