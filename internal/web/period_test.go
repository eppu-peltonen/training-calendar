package web_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"training-calendar/internal/diary"
)

// hm writes a duration as h:mm, the way the pages do.
func hm(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	return fmt.Sprintf("%d:%02d", m/60, m%60)
}

func TestWeekTotalsAndZoneBarsMatchSum(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	week := diary.WeekOf(diary.NewDate(2026, time.December, 3))
	list, err := app.db.ActivitiesBetween(context.Background(), week.Monday, week.Sunday())
	if err != nil {
		t.Fatal(err)
	}
	sum := diary.Sum(list)

	body := app.get(t, "/")

	wantAll(t, "the week", body,
		fmt.Sprintf(`<span id="total-sessions">%d</span>`, sum.Sessions),
		fmt.Sprintf(`<dd id="total-duration">%s</dd>`, hm(sum.Duration)),
		fmt.Sprintf(`<dd id="total-distance">%.2f<span class="totals__unit">km</span></dd>`, sum.Distance/1000),
		fmt.Sprintf(`<dd id="total-calories">%.0f<span class="totals__unit">kcal</span></dd>`, sum.Calories),
	)
	// The fixture week's zones: 29.5, 57, 96.5, 37 and 5 minutes.
	for i, want := range []string{"0:30", "0:57", "1:37", "0:37", "0:05"} {
		if got := hm(sum.Zones[i]); got != want {
			t.Errorf("Sum gives zone %d %s, want %s", i+1, got, want)
		}
		wantAll(t, "the week", body, fmt.Sprintf(`<span class="zone__time" id="zone-%d">%s</span>`, i+1, want))
	}
	// Zone 3 has 5790 of the 13500 seconds in zones.
	wantAll(t, "the week", body, `style="width: 43%"`)
}

func TestWeekStripDotsTrainingDays(t *testing.T) {
	body := syncedApp(t, diary.NewDate(2026, time.December, 3)).get(t, "/")

	trained := map[string]bool{"30": true, "1": false, "2": true, "3": false, "4": true, "5": false, "6": true}
	days := strings.Split(body, `<li><a class="day-strip__day`)[1:]
	if len(days) != 7 {
		t.Fatalf("the strip has %d days, want 7:\n%s", len(days), body)
	}
	for _, day := range days {
		date := regexp.MustCompile(`day-strip__date">(\d+)<`).FindStringSubmatch(day)
		if date == nil {
			t.Fatalf("a day in the strip has no date:\n%s", day)
		}
		if got := strings.Contains(day, `aria-label="Trained"`); got != trained[date[1]] {
			t.Errorf("day %s has a dot: %v, want %v", date[1], got, trained[date[1]])
		}
		if got := strings.HasPrefix(day, " day-strip__day--today"); got != (date[1] == "3") {
			t.Errorf("day %s is marked today: %v", date[1], got)
		}
	}
}

func TestMovingBetweenWeeksSwapsTheFragment(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))

	body := app.fragment(t, "/week/2026-11-25")

	wantAll(t, "the week fragment", body,
		`<div id="period"`,
		"Week 23 Nov – 29 Nov 2026",
		"Indoor Cycling",
		`href="/week/2026-11-16" hx-get="/week/2026-11-16" hx-target="#period" hx-swap="outerHTML show:window:top" hx-push-url="true"`,
		`hx-get="/week/2026-11-30"`,
	)
	for _, whole := range []string{"<html", `id="sync-status"`, `class="nav-bar"`} {
		if strings.Contains(body, whole) {
			t.Errorf("the fragment has %q of the whole page", whole)
		}
	}
	wantAll(t, "the week page", app.get(t, "/week/2026-11-25"), "<html", "Week 23 Nov – 29 Nov 2026", `class="nav-bar"`)

	restore := httptest.NewRequest(http.MethodGet, "/week/2026-11-25", nil)
	restore.AddCookie(app.logIn(t))
	restore.Header.Set("HX-Request", "true")
	restore.Header.Set("HX-History-Restore-Request", "true")
	if body := app.do(restore).Body.String(); !strings.Contains(body, "<html") {
		t.Errorf("restoring history does not get the whole page:\n%s", body)
	}
}

func TestNavigationBarOpensWeekAndMonth(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))

	wantAll(t, "this week", app.get(t, "/"),
		`<a class="nav-bar__item" href="/" aria-current="page">`,
		`<a class="nav-bar__item" href="/month/2026-12">`,
		`<span class="nav-bar__label">Year</span>`,
	)
	wantAll(t, "a month", app.get(t, "/month/2026-10"),
		`<a class="nav-bar__item" href="/">`,
		`<a class="nav-bar__item" href="/month/2026-12" aria-current="page">`,
	)
}

func TestMonthShowsSessionsAndWeekSummaries(t *testing.T) {
	body := syncedApp(t, diary.NewDate(2026, time.December, 8)).get(t, "/month/2026-12")

	wantAll(t, "the month", body,
		"<h1>December 2026</h1>",
		`hx-get="/month/2026-11"`, `hx-get="/month/2027-01"`,
		// The month's own days: strength, skiing, the New York run and the walk.
		`<span id="total-sessions">4</span>`,
		`<dd id="total-duration">3:25</dd>`,
		`<dd id="total-distance">28.70<span class="totals__unit">km</span></dd>`,
		`<dd id="total-calories">1880<span class="totals__unit">kcal</span></dd>`,
		// Each week's summary covers the whole week, as its cells show it.
		`<dd id="week-2026-11-30-duration">3:45</dd>`,
		`<dd id="week-2026-11-30-distance">35.50 km</dd>`,
		`<dd id="week-2026-11-30-sessions">4</dd>`,
		`<dd id="week-2026-11-30-calories">2400 kcal</dd>`,
		`<dd id="week-2026-12-07-duration">0:40</dd>`,
		`<dd id="week-2026-12-07-sessions">1</dd>`,
		`<dd id="week-2026-12-28-sessions">0</dd>`,
		`<div class="month-day month-day--outside">`+"\n"+`<a class="month-day__date" href="/day/2026-11-30"`,
		`<div class="month-day month-day--today">`+"\n"+`<a class="month-day__date" href="/day/2026-12-08"`,
		`href="/activity/10000000002" title="Helsinki Running">`,
		`<span class="month-session__time">1:30</span><span class="effort" role="img" aria-label="Effort 4 of 5`,
		`href="/activity/10000000006" title="Helsinki Walking">`,
	)
	if n := strings.Count(body, `<section class="month-week"`); n != 5 {
		t.Errorf("the month has %d weeks, want 5", n)
	}
	if strings.Contains(body, "Indoor Cycling") || strings.Contains(body, "week-2026-11-23") {
		t.Error("the month shows a week before its first")
	}
	// Each session has a dot for the phone; the 4th has one.
	cell := body[strings.Index(body, `href="/day/2026-12-04"`):]
	cell = cell[:strings.Index(cell, `<div class="month-day`)]
	if strings.Count(cell, `class="sport-dot sport-`) != 1 {
		t.Errorf("the 4th lacks its sport dot:\n%s", cell)
	}
}

func TestUnknownMonthIsNotFound(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))
	req := httptest.NewRequest(http.MethodGet, "/month/2026-13", nil)
	req.AddCookie(app.logIn(t))
	if rec := app.do(req); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "YYYY-MM") {
		t.Errorf("GET /month/2026-13: status %d: %s", rec.Code, rec.Body)
	}
}

func TestSportsSheetAddsUpToTheTotals(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))

	week := app.fragment(t, "/week/2026-12-02/sports")
	wantAll(t, "the week by sport", week,
		`<dialog class="sheet" open`,
		"By sport · Week 30 Nov – 6 Dec 2026",
		`<li class="list-item" id="sport-running">`,
		"2 sessions · 1:30 · 15.00 km · 1050 kcal",
		"1 session · 1:30 · 20.50 km · 1100 kcal",
		"1 session · 0:45 · 0.00 km · 250 kcal",
		`id="sports-total">All sports: 4 sessions · 3:45 · 35.50 km · 2400 kcal</p>`,
		`<form method="dialog"`,
	)
	// The total equals the week's own totals card.
	wantAll(t, "the week", app.get(t, "/week/2026-12-02"), `<dd id="total-duration">3:45</dd>`, `hx-get="/week/2026-11-30/sports" hx-target="#sheet"`)

	month := app.fragment(t, "/month/2026-12/sports")
	wantAll(t, "the month by sport", month,
		"By sport · December 2026",
		`id="sports-total">All sports: 4 sessions · 3:25 · 28.70 km · 1880 kcal</p>`,
	)
	if strings.Contains(month, "1050 kcal") {
		t.Error("the month's running counts the run of 30 November")
	}
}

func TestSportColoursComeFromTheStylesheet(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))
	css := app.get(t, "/static/app.css")
	for n := range 12 {
		if !strings.Contains(css, fmt.Sprintf(".sport-%d {", n)) {
			t.Errorf("the stylesheet lacks .sport-%d", n)
		}
	}

	month := app.get(t, "/month/2026-12")
	sheet := app.fragment(t, "/week/2026-12-02/sports")
	colour := regexp.MustCompile(`sport-icon (sport-\d+)`)
	running := colour.FindStringSubmatch(sheet[strings.Index(sheet, `id="sport-running"`):])
	inMonth := colour.FindStringSubmatch(month[strings.Index(month, `href="/activity/10000000002"`):])
	if running == nil || inMonth == nil || running[1] != inMonth[1] {
		t.Errorf("running is %v in the sheet and %v in the month, want one colour", running, inMonth)
	}
}

func TestMonthGridTurnsIntoDotsOnAPhone(t *testing.T) {
	css := syncedApp(t, diary.NewDate(2026, time.December, 8)).get(t, "/static/app.css")

	// Phone first: dots shown, rows hidden, the summary below its week; from 600 px the other way.
	phone, wide, ok := strings.Cut(css, "@media (min-width: 600px) {\n  .month-week {")
	if !ok {
		t.Fatal("the stylesheet lacks the month grid's media query")
	}
	for _, want := range []string{".month-day__sessions {\n  display: none;", ".week-summary {\n  grid-column: 1 / -1;", "repeat(7, minmax(0, 1fr))"} {
		if !strings.Contains(phone, want) {
			t.Errorf("the phone layout lacks %q", want)
		}
	}
	for _, want := range []string{".month-day__dots {\n    display: none;", ".month-day__sessions {\n    display: block;"} {
		if !strings.Contains(wide, want) {
			t.Errorf("the wide layout lacks %q", want)
		}
	}
}

func TestWideScreensGetARailAndTheWeekInTwoColumns(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 8))
	css := app.get(t, "/static/app.css")

	// Phone first: the bar at the bottom; from 600 px a rail at the left; from 1200 px the week
	// splits into two columns.
	phone, wide, ok := strings.Cut(css, "@media (min-width: 600px) {\n  body:has(.nav-bar) {")
	if !ok {
		t.Fatal("the stylesheet lacks the navigation rail's media query")
	}
	if !strings.Contains(phone, ".nav-bar {\n  position: fixed;\n  inset: auto 0 0;") {
		t.Error("the phone layout lacks the navigation bar at the bottom")
	}
	for _, want := range []string{"padding-left: calc(80px + env(safe-area-inset-left));", "inset: 0 auto 0 0;\n    flex-direction: column;"} {
		if !strings.Contains(wide, want) {
			t.Errorf("the rail lacks %q", want)
		}
	}
	_, large, ok := strings.Cut(css, "@media (min-width: 1200px) {\n  .period--week")
	if !ok || !strings.Contains(large, ".week-columns {\n    display: grid;\n    grid-template-columns: repeat(2, minmax(0, 1fr));") {
		t.Error("the stylesheet lacks the week's two columns from 1200 px")
	}

	week := app.get(t, "/week/2026-11-30")
	wantAll(t, "the week page", week, `class="period period--week"`, `<div class="week-columns">`)
	zones, sessions := strings.Index(week, `id="zones"`), strings.Index(week, "Helsinki Running")
	second := strings.LastIndex(week[:sessions], `<div class="week-column">`)
	if zones < 0 || sessions < 0 || second < zones {
		t.Error("the zones and the sessions are not in separate columns")
	}
}
