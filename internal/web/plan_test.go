package web_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"training-calendar/internal/diary"
)

// planApp is the app on Tuesday 8 December 2026, the week of 7 to 13 December.
func planApp(t *testing.T) testApp {
	t.Helper()
	return syncedApp(t, diary.NewDate(2026, time.December, 8))
}

func planForm(date, sport, title, minutes, km string) url.Values {
	return url.Values{"date": {date}, "sport": {sport}, "title": {title}, "minutes": {minutes}, "km": {km}, "notes": {"Keep it easy."}}
}

// addPlan adds a plan through its dialog and returns its id as the pages link it.
func (a testApp) addPlan(t *testing.T, form url.Values) string {
	t.Helper()
	rec := a.post(t, "/plan", form)
	wantPlansChanged(t, "adding a plan", rec)
	return a.planID(t, form.Get("date"), form.Get("title"))
}

// planID finds the id of the plan titled title in the day view of date.
func (a testApp) planID(t *testing.T, date, title string) string {
	t.Helper()
	body := a.get(t, "/day/"+date)
	m := regexp.MustCompile(`hx-get="/plan/(\d+)" hx-target="#dialog">` + regexp.QuoteMeta(html.EscapeString(title)) + `<`).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("the day %s lacks the plan %q:\n%s", date, title, body)
	}
	return m[1]
}

// wantPlansChanged checks the answer to a change empties the dialog and tells the page.
func wantPlansChanged(t *testing.T, what string, rec *httptest.ResponseRecorder) {
	t.Helper()
	if rec.Code != http.StatusOK || rec.Header().Get("HX-Trigger") != "planned" || rec.Body.Len() != 0 {
		t.Fatalf("%s: status %d, HX-Trigger %q:\n%s", what, rec.Code, rec.Header().Get("HX-Trigger"), rec.Body)
	}
}

func TestNewPlanDialogOffersTheDayAndTheSports(t *testing.T) {
	body := planApp(t).fragment(t, "/plan/new?date=2026-12-09")

	wantAll(t, "the new plan dialog", body,
		`<dialog class="dialog"`,
		`hx-post="/plan" hx-target="#dialog"`,
		`type="date" name="date" value="2026-12-09"`,
		`<option value="running">`, `<option value="skate_skiing_ws">`,
	)
	if strings.Contains(body, "Delete") {
		t.Error("a new plan offers to be deleted")
	}
}

func TestAddedPlanSurvivesAReload(t *testing.T) {
	app := planApp(t)

	app.addPlan(t, planForm("2026-12-09", "Running", "Tempo <intervals>", "60", "10,5"))

	week := app.get(t, "/")
	wantAll(t, "the week", week,
		`data-plan-date="2026-12-09"`,
		`>Tempo &lt;intervals&gt;</button>`,
		"running · 1:00 · 10.50 km",
		`<a class="day-strip__day" href="/day/2026-12-09" data-drop-date="2026-12-09">`,
		`<span id="total-sessions">1</span>`, // a plan is not a session done
		`hx-trigger="planned from:body"`,
	)
	wantAll(t, "the day", app.get(t, "/day/2026-12-09"), `id="day-plans"`, "Tempo &lt;intervals&gt;")
	wantAll(t, "the month", app.get(t, "/month/2026-12"),
		`title="Planned: Tempo &lt;intervals&gt;"`,
		`data-drop-date="2026-12-09"`,
		`<span class="plan-dot sport-`,
	)
	if strings.Contains(app.get(t, "/day/2026-12-10"), "Tempo") {
		t.Error("the plan shows on another day")
	}
}

func TestPlanWithProblemsShowsThemAndKeepsWhatWasWritten(t *testing.T) {
	app := planApp(t)

	rec := app.post(t, "/plan", planForm("", "", "Long run", "0", "far"))

	if rec.Code != http.StatusOK || rec.Header().Get("HX-Trigger") != "" {
		t.Fatalf("a plan with problems: status %d, HX-Trigger %q", rec.Code, rec.Header().Get("HX-Trigger"))
	}
	wantAll(t, "the dialog", rec.Body.String(),
		`<ul class="dialog__problems" role="alert">`,
		"Pick the date of the plan.",
		"Choose a sport",
		"Write the planned duration in whole minutes, from 1 to 1440.",
		"Write the distance in kilometres",
		`name="title" value="Long run"`,
		`name="km" value="far"`,
	)
	if strings.Contains(app.get(t, "/"), "Long run") {
		t.Error("a plan with problems was saved")
	}
}

func TestEditedPlanSurvivesAReload(t *testing.T) {
	app := planApp(t)
	id := app.addPlan(t, planForm("2026-12-09", "running", "Tempo", "60", "10"))

	dialog := app.fragment(t, "/plan/"+id)
	wantAll(t, "the edit dialog", dialog,
		`hx-post="/plan/`+id+`" hx-target="#dialog"`,
		`name="title" value="Tempo"`,
		`name="minutes" value="60"`,
		`name="km" value="10"`,
		`>Keep it easy.</textarea>`,
		`hx-post="/plan/`+id+`/move"`, `type="date" name="date" value="2026-12-09" required`,
		`hx-post="/plan/`+id+`/delete"`,
	)

	rec := app.post(t, "/plan/"+id, url.Values{"date": {"2026-12-09"}, "sport": {"cycling"}, "title": {"Ride"}, "minutes": {"90"}})
	wantPlansChanged(t, "saving the plan", rec)

	day := app.get(t, "/day/2026-12-09")
	wantAll(t, "the day", day, ">Ride</button>", "cycling · 1:30</div>")
	if strings.Contains(day, "Tempo") || strings.Contains(day, "km</div>") {
		t.Errorf("the edited plan keeps what it said before:\n%s", day)
	}
}

func TestMovedPlanSurvivesAReload(t *testing.T) {
	app := planApp(t)
	id := app.addPlan(t, planForm("2026-12-09", "running", "Tempo", "60", ""))

	// What the drag posts, and the move dialog too.
	wantPlansChanged(t, "moving the plan", app.post(t, "/plan/"+id+"/move", url.Values{"date": {"2026-12-12"}}))

	if strings.Contains(app.get(t, "/day/2026-12-09"), "Tempo") {
		t.Error("the moved plan is still on its old day")
	}
	if got := app.planID(t, "2026-12-12", "Tempo"); got != id {
		t.Errorf("the plan on its new day has id %s, want %s", got, id)
	}
	wantAll(t, "the week", app.get(t, "/"), `data-plan-move="/plan/`+id+`/move" data-plan-date="2026-12-12"`)

	if rec := app.post(t, "/plan/"+id+"/move", url.Values{"date": {"12.12.2026"}}); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "YYYY-MM-DD") {
		t.Errorf("moving to a date that is none: status %d: %s", rec.Code, rec.Body)
	}
}

func TestDeletedPlanIsGone(t *testing.T) {
	app := planApp(t)
	id := app.addPlan(t, planForm("2026-12-09", "running", "Tempo", "60", ""))

	wantPlansChanged(t, "deleting the plan", app.post(t, "/plan/"+id+"/delete", nil))

	if strings.Contains(app.get(t, "/"), "Tempo") {
		t.Error("the deleted plan still shows")
	}
	if rec := app.post(t, "/plan/"+id+"/delete", nil); rec.Code != http.StatusNotFound {
		t.Errorf("deleting it again: status %d, want 404", rec.Code)
	}
}

func TestCopyingAWeekDuplicatesEveryPlanWeeksLater(t *testing.T) {
	app := planApp(t)
	app.addPlan(t, planForm("2026-12-07", "running", "Monday run", "45", "8"))
	app.addPlan(t, planForm("2026-12-13", "skate_skiing_ws", "Sunday ski", "120", ""))
	app.addPlan(t, planForm("2026-12-14", "running", "Run of the next week", "30", ""))

	wantAll(t, "the copy dialog", app.fragment(t, "/week/2026-12-09/copy"),
		`hx-post="/week/2026-12-07/copy"`, `name="to" value="2026-12-14"`)

	rec := app.post(t, "/week/2026-12-09/copy", url.Values{"to": {"2026-12-23"}}) // two weeks on
	if rec.Code != http.StatusOK || rec.Header().Get("HX-Trigger") != "planned" {
		t.Fatalf("copying the week: status %d:\n%s", rec.Code, rec.Body)
	}
	wantAll(t, "the copy answer", rec.Body.String(), "Copied 2 plans to Week 21 Dec – 27 Dec 2026.", `href="/week/2026-12-21"`)

	later := app.get(t, "/week/2026-12-21")
	wantAll(t, "the week copied to", later,
		`data-plan-date="2026-12-21"`, ">Monday run</button>", "running · 0:45 · 8.00 km",
		`data-plan-date="2026-12-27"`, ">Sunday ski</button>", "skate_skiing_ws · 2:00</div>",
	)
	if n := strings.Count(later, `<li class="list-item plan"`); n != 2 {
		t.Errorf("the week copied to has %d plans, want 2", n)
	}
	if strings.Contains(later, "Run of the next week") {
		t.Error("a plan of another week was copied")
	}
	if n := strings.Count(app.get(t, "/"), `<li class="list-item plan"`); n != 2 {
		t.Errorf("the week copied from has %d plans, want its 2", n)
	}
}

func TestCopyingAWeekNeedsAnotherWeekAndPlans(t *testing.T) {
	app := planApp(t)
	app.addPlan(t, planForm("2026-12-07", "running", "Monday run", "45", ""))

	same := app.post(t, "/week/2026-12-07/copy", url.Values{"to": {"2026-12-10"}})
	wantAll(t, "copying to the same week", same.Body.String(), "Pick a day in another week")
	empty := app.post(t, "/week/2026-12-21/copy", url.Values{"to": {"2026-12-28"}})
	wantAll(t, "copying an empty week", empty.Body.String(), "This week has no plans to copy.")
	if strings.Contains(app.get(t, "/week/2026-12-28"), "Monday run") {
		t.Error("a refused copy added plans")
	}
}

func TestUnknownPlanIsNotFound(t *testing.T) {
	app := planApp(t)
	req := httptest.NewRequest(http.MethodGet, "/plan/42", nil)
	req.AddCookie(app.logIn(t))
	if rec := app.do(req); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Reload the page") {
		t.Errorf("GET /plan/42: status %d: %s", rec.Code, rec.Body)
	}
	if rec := app.post(t, "/plan/42", planForm("", "running", "Tempo", "60", "")); rec.Code != http.StatusNotFound {
		t.Errorf("saving plan 42: status %d, want 404", rec.Code)
	}
	if rec := app.post(t, "/plan/42/move", url.Values{"date": {"2026-12-12"}}); rec.Code != http.StatusNotFound {
		t.Errorf("moving plan 42: status %d, want 404", rec.Code)
	}
}

func TestPlanChangesNeedTheCSRFToken(t *testing.T) {
	app := planApp(t)
	session := app.logIn(t)
	for _, path := range []string{"/plan", "/plan/1", "/plan/1/move", "/plan/1/delete", "/week/2026-12-07/copy"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(planForm("2026-12-09", "running", "x", "60", "").Encode()))
		req.AddCookie(session)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if rec := app.do(req); rec.Code != http.StatusForbidden {
			t.Errorf("POST %s without CSRF: status %d, want 403", path, rec.Code)
		}
	}
}

func TestPagesLoadTheDragScript(t *testing.T) {
	app := planApp(t)
	wantAll(t, "the week", app.get(t, "/"), `<script src="/static/plans.js" defer></script>`, `<div id="dialog"></div>`)
	wantAll(t, "the day", app.get(t, "/day/2026-12-09"), `<script src="/static/plans.js" defer></script>`, `<div id="dialog"></div>`)
	wantAll(t, "the script", app.get(t, "/static/plans.js"), "setPointerCapture", "htmx.ajax", "showModal")
}
