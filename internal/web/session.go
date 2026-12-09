package web

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"training-calendar/internal/diary"
)

// maxNote is the longest note, in characters, a session takes.
const maxNote = 4000

type sessionView struct {
	Activity diary.Activity
	Effort   diary.Effort
	Zones    []zoneRow // nil when Garmin recorded no zone times
	Note     noteForm
	CSRF     string
}

// zoneRow is the time in one heart rate zone, with the zone's limits when Garmin sent them.
type zoneRow struct {
	Zone    int
	Time    time.Duration
	Percent int    // of the time in all zones
	Limits  string // "" when the limits are unknown
}

// noteForm is the note field of a session; Saved shows after the note is saved.
type noteForm struct {
	ID      int64
	Note    string
	Saved   bool
	Problem string
}

func (a *app) sessionPage(w http.ResponseWriter, r *http.Request) {
	act, ok := a.activityOf(w, r)
	if !ok {
		return
	}
	view, err := a.sessionOf(r.Context(), act)
	if err != nil {
		failed(w, "read the session", err)
		return
	}
	view.CSRF = tokenOf(r.Context()).CSRF()
	render(w, http.StatusOK, "session.html", view)
}

func (a *app) sessionOf(ctx context.Context, act diary.Activity) (sessionView, error) {
	date := act.LocalDate()
	history, err := a.Store.ActivitiesBetween(ctx, diary.EffortHistoryFrom(date), date)
	if err != nil {
		return sessionView{}, fmt.Errorf("read the activities up to %s: %w", date, err)
	}
	limits, known, err := a.Store.ZoneLimits(ctx)
	if err != nil {
		return sessionView{}, fmt.Errorf("read the heart rate zones: %w", err)
	}
	var lim *diary.ZoneLimits
	if known {
		lim = &limits
	}
	return sessionView{
		Activity: act,
		Effort:   diary.EffortOf(act, history),
		Zones:    zoneRows(act.Zones, lim),
		Note:     noteForm{ID: act.ID, Note: act.Note},
	}, nil
}

func (a *app) saveNote(w http.ResponseWriter, r *http.Request) {
	id, ok := idOf(w, r)
	if !ok {
		return
	}
	// Form encoding writes each byte of a 4-byte character as %XX.
	r.Body = http.MaxBytesReader(w, r.Body, 12*maxNote+1024)
	form := noteForm{ID: id, Note: strings.TrimSpace(r.PostFormValue("note"))}
	if n := utf8.RuneCountInString(form.Note); n > maxNote {
		form.Problem = fmt.Sprintf("The note has %d characters; shorten it to %d and save again.", n, maxNote)
		render(w, http.StatusOK, "note-form", form)
		return
	}
	found, err := a.Store.SetNote(r.Context(), id, form.Note)
	if err != nil {
		failed(w, "save the note", err)
		return
	}
	if !found {
		noSuchSession(w)
		return
	}
	form.Saved = true
	render(w, http.StatusOK, "note-form", form)
}

func (a *app) setExcluded(w http.ResponseWriter, r *http.Request) {
	id, ok := idOf(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	act := diary.Activity{ID: id, Excluded: r.PostFormValue("excluded") == "on"}
	found, err := a.Store.SetExcluded(r.Context(), id, act.Excluded)
	if err != nil {
		failed(w, "save the exclusion", err)
		return
	}
	if !found {
		noSuchSession(w)
		return
	}
	render(w, http.StatusOK, "exclude-switch", act)
}

// activityOf reads the activity the path names, answering the request itself when it cannot.
func (a *app) activityOf(w http.ResponseWriter, r *http.Request) (diary.Activity, bool) {
	id, ok := idOf(w, r)
	if !ok {
		return diary.Activity{}, false
	}
	act, found, err := a.Store.Activity(r.Context(), id)
	if err != nil {
		failed(w, "read the session", err)
		return act, false
	}
	if !found {
		noSuchSession(w)
	}
	return act, found
}

func idOf(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		noSuchSession(w)
		return 0, false
	}
	return id, true
}

func noSuchSession(w http.ResponseWriter) {
	http.Error(w, "No such session. Go back to the week and open it from there.", http.StatusNotFound)
}

// zoneRows lays out the time in zones, or returns nil when it is unknown.
func zoneRows(z *diary.Zones, limits *diary.ZoneLimits) []zoneRow {
	if z == nil {
		return nil
	}
	total := z.Total()
	rows := make([]zoneRow, diary.ZoneCount)
	for i, d := range z {
		row := zoneRow{Zone: i + 1, Time: d}
		if total > 0 {
			row.Percent = int(math.Round(100 * float64(d) / float64(total)))
		}
		if limits != nil {
			low, high := limits.Range(i + 1)
			row.Limits = fmt.Sprintf("%d–%d bpm", low, high)
		}
		rows[i] = row
	}
	return rows
}
