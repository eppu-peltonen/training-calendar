package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// planItem returns the list item of the plan titled title in the day view of date.
func (a testApp) planItem(t *testing.T, date, title string) string {
	t.Helper()
	for _, item := range strings.Split(a.get(t, "/day/"+date), `<li class="list-item plan"`)[1:] {
		if strings.Contains(item, ">"+title+"</button>") {
			return item[:strings.Index(item, "</li>")]
		}
	}
	t.Fatalf("the day %s lacks the plan %q", date, title)
	return ""
}

func TestWeekWithTwoOfThreePlansDoneShows2Of3(t *testing.T) {
	app := planApp(t) // Tuesday 8 December; the week before has the fixture sessions
	app.addPlan(t, planForm("2026-11-30", "running", "Monday run", "50", ""))
	app.addPlan(t, planForm("2026-12-02", "strength_training", "Gym", "45", ""))
	app.addPlan(t, planForm("2026-12-03", "running", "Thursday run", "45", ""))

	week := app.get(t, "/week/2026-11-30")

	wantAll(t, "the week", week,
		`<span class="totals__of" id="total-planned" title="Sessions planned">/3</span>`,
		`<span id="total-sessions">4</span>`,
		`data-plan-state="done" data-plan-move`, `<a class="list-item__link" href="/activity/10000000002">Helsinki Running</a>`,
		`<span class="chip">Missed</span> running · 0:45</div>`,
	)
	wantAll(t, "the month", app.get(t, "/month/2026-12"),
		`<dd id="week-2026-11-30-plans">2/3</dd>`,
		`<dd id="week-2026-12-07-plans">0/0</dd>`,
		`<span class="totals__of" id="total-planned" title="Sessions planned">/2</span>`, // the run of 30 November is in November
		`data-plan-state="missed" hx-get=`, `title="Missed: Thursday run"`,
		`title="Done: Gym"`,
	)
	if strings.Contains(app.get(t, "/year/2026"), `id="total-planned"`) {
		t.Error("the year shows plans done, though it shows no plans")
	}
}

func TestPlanForTodayIsNotMissedYet(t *testing.T) {
	app := planApp(t)
	app.addPlan(t, planForm("2026-12-08", "running", "Run today", "30", ""))

	if item := app.planItem(t, "2026-12-08", "Run today"); strings.Contains(item, "data-plan-state") {
		t.Errorf("today's plan is marked:\n%s", item)
	}
	wantAll(t, "the week", app.get(t, "/"), `<span class="totals__of" id="total-planned" title="Sessions planned">/1</span>`)
}

func TestManualMatchSurvivesAResyncAndCanBeRemoved(t *testing.T) {
	app := planApp(t)
	id := app.addPlan(t, planForm("2026-12-04", "running", "Run", "60", ""))
	if item := app.planItem(t, "2026-12-04", "Run"); !strings.Contains(item, `data-plan-state="missed"`) {
		t.Fatalf("a run with only skiing that day is not missed:\n%s", item)
	}

	wantAll(t, "the edit dialog", app.fragment(t, "/plan/"+id),
		`hx-post="/plan/`+id+`/match"`,
		`<option value="auto" selected>Match automatically</option>`,
		`<option value="10000000004">12:00 Skate Skiing · 1:30</option>`,
		`<option value="none">Not done</option>`,
	)

	wantPlansChanged(t, "choosing the skiing", app.post(t, "/plan/"+id+"/match", url.Values{"match": {"10000000004"}}))
	app.syncNow(t)

	item := app.planItem(t, "2026-12-04", "Run")
	wantAll(t, "the plan after a resync", item, `data-plan-state="done"`, `href="/activity/10000000004">Skate Skiing</a>`)
	wantAll(t, "the edit dialog", app.fragment(t, "/plan/"+id), `<option value="10000000004" selected>`)

	wantPlansChanged(t, "removing the match", app.post(t, "/plan/"+id+"/match", url.Values{"match": {"none"}}))
	wantAll(t, "the plan with no match", app.planItem(t, "2026-12-04", "Run"), `data-plan-state="missed"`)
	wantAll(t, "the week", app.get(t, "/week/2026-12-04"), `<span class="totals__of" id="total-planned" title="Sessions planned">/1</span>`)
}

func TestRemovedMatchOverridesTheRule(t *testing.T) {
	app := planApp(t)
	id := app.addPlan(t, planForm("2026-11-30", "running", "Monday run", "60", ""))

	wantPlansChanged(t, "removing the match", app.post(t, "/plan/"+id+"/match", url.Values{"match": {"none"}}))
	wantAll(t, "the plan", app.planItem(t, "2026-11-30", "Monday run"), `data-plan-state="missed"`)

	wantPlansChanged(t, "matching automatically", app.post(t, "/plan/"+id+"/match", url.Values{"match": {"auto"}}))
	wantAll(t, "the plan", app.planItem(t, "2026-11-30", "Monday run"), `data-plan-state="done"`, "Helsinki Running")
}

func TestMatchMustBeASessionOfThePlansDay(t *testing.T) {
	app := planApp(t)
	id := app.addPlan(t, planForm("2026-12-04", "running", "Run", "60", ""))

	for _, value := range []string{"10000000002", "", "42x"} { // 10000000002 is on 30 November
		rec := app.post(t, "/plan/"+id+"/match", url.Values{"match": {value}})
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Pick one of the sessions") {
			t.Errorf("matching %q: status %d: %s", value, rec.Code, rec.Body)
		}
	}
	if rec := app.post(t, "/plan/42/match", url.Values{"match": {"auto"}}); rec.Code != http.StatusNotFound {
		t.Errorf("matching plan 42: status %d, want 404", rec.Code)
	}
}
