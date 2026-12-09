package web

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"training-calendar/internal/diary"
)

// Limits on what a plan's form takes.
const (
	maxTitle      = 200
	maxSport      = 100
	maxPlanMinute = 24 * 60
	maxPlanKm     = 1000
)

// planFields are a plan's form fields as the user wrote them, so a form with problems shows
// again with what was written.
type planFields struct {
	Date       string // only a new plan's form has it; an existing plan moves on its own
	Sport      string
	Title      string
	Minutes    string
	Kilometres string
	Notes      string
}

// planFieldsOf reads the plan's form from the request.
func planFieldsOf(w http.ResponseWriter, r *http.Request) planFields {
	// Form encoding writes each byte of a 4-byte character as %XX.
	r.Body = http.MaxBytesReader(w, r.Body, 12*(maxNote+maxTitle+maxSport)+1024)
	return planFields{
		Date:       strings.TrimSpace(r.PostFormValue("date")),
		Sport:      strings.TrimSpace(r.PostFormValue("sport")),
		Title:      strings.TrimSpace(r.PostFormValue("title")),
		Minutes:    strings.TrimSpace(r.PostFormValue("minutes")),
		Kilometres: strings.TrimSpace(r.PostFormValue("km")),
		Notes:      strings.TrimSpace(r.PostFormValue("notes")),
	}
}

// fieldsOfPlan writes a stored plan into its form.
func fieldsOfPlan(p diary.Plan) planFields {
	f := planFields{
		Date:    p.Date.String(),
		Sport:   p.Sport,
		Title:   p.Title,
		Minutes: strconv.Itoa(int(p.Duration / time.Minute)),
		Notes:   p.Notes,
	}
	if p.Distance > 0 {
		f.Kilometres = strconv.FormatFloat(p.Distance/1000, 'f', -1, 64)
	}
	return f
}

// plan reads the plan the fields describe, all but its date; problems say what to fix when
// they don't describe one.
func (f planFields) plan() (p diary.Plan, problems []string) {
	p.Sport = sportKey(f.Sport)
	switch n := utf8.RuneCountInString(p.Sport); {
	case n == 0:
		problems = append(problems, "Choose a sport, such as running.")
	case n > maxSport:
		problems = append(problems, fmt.Sprintf("Shorten the sport to %d characters.", maxSport))
	}
	p.Title = f.Title
	switch n := utf8.RuneCountInString(p.Title); {
	case n == 0:
		problems = append(problems, "Write a title.")
	case n > maxTitle:
		problems = append(problems, fmt.Sprintf("Shorten the title to %d characters.", maxTitle))
	}
	minutes, err := strconv.Atoi(f.Minutes)
	if err != nil || minutes < 1 || minutes > maxPlanMinute {
		problems = append(problems, fmt.Sprintf("Write the planned duration in whole minutes, from 1 to %d.", maxPlanMinute))
	}
	p.Duration = time.Duration(minutes) * time.Minute
	if f.Kilometres != "" {
		// A Finnish keyboard writes a decimal comma.
		km, err := strconv.ParseFloat(strings.ReplaceAll(f.Kilometres, ",", "."), 64)
		if err != nil || math.IsNaN(km) || km < 0 || km > maxPlanKm {
			problems = append(problems, fmt.Sprintf("Write the distance in kilometres, as in 10 or 10.5, up to %d, or leave it empty.", maxPlanKm))
		}
		p.Distance = km * 1000
	}
	p.Notes = f.Notes
	if n := utf8.RuneCountInString(p.Notes); n > maxNote {
		problems = append(problems, fmt.Sprintf("The notes have %d characters; shorten them to %d.", n, maxNote))
	}
	return p, problems
}

// newPlan reads a new plan, its date included.
func (f planFields) newPlan() (diary.Plan, []string) {
	p, problems := f.plan()
	date, err := diary.ParseDate(f.Date)
	if err != nil {
		problems = append([]string{"Pick the date of the plan."}, problems...)
	}
	p.Date = date
	return p, problems
}

// sportKey writes a sport as Garmin's sport keys are written, such as "trail_running", so a
// plan's sport can equal the sport of the activity that completes it.
func sportKey(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(s)), "_")
}
