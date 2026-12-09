// Package web serves the training diary as server-rendered HTML for htmx. Every page and
// fragment except the login page and static files needs a login.
package web

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"math"
	"net/http"
	"sync"
	"time"

	"training-calendar/internal/auth"
	"training-calendar/internal/diary"
	"training-calendar/internal/garminsync"
	"training-calendar/internal/store"
)

//go:embed templates/*.html
var templateFiles embed.FS

//go:embed static
var staticFiles embed.FS

var pages = template.Must(template.New("").Funcs(template.FuncMap{
	"hm":   hoursMinutes,
	"km":   kilometres,
	"kcal": func(c float64) string { return fmt.Sprintf("%.0f", c) },
	"when": func(t time.Time) string { return t.Format("Mon 2 Jan 15:04") },
}).ParseFS(templateFiles, "templates/*.html"))

// Config is what the app needs.
type Config struct {
	Store    *store.Store
	Clock    diary.Clock
	Password auth.Hash                   // the one user's password
	Sync     func(context.Context) error // syncs from Garmin and records the outcome in the store
}

type app struct {
	Config
	limiter *auth.Limiter
	// checking lets one login attempt at a time hash its password, which bounds the memory
	// argon2id takes and makes the limiter see attempts in order.
	checking sync.Mutex
}

// New returns the app's routes.
func New(cfg Config) http.Handler {
	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err) // the embedded directory is part of the build
	}
	a := &app{Config: cfg, limiter: auth.NewLimiter()}
	private := http.NewServeMux()
	private.HandleFunc("GET /{$}", a.weekPage)
	private.HandleFunc("POST /sync", a.sync)

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	mux.HandleFunc("GET /login", a.loginPage)
	mux.HandleFunc("POST /login", a.login)
	mux.Handle("/", a.requireLogin(private))
	return mux
}

type weekView struct {
	Week       diary.Week
	Activities []diary.Activity
	Totals     diary.Totals
	Health     garminsync.Health
	CSRF       string
}

func (a *app) weekPage(w http.ResponseWriter, r *http.Request) {
	a.renderWeek(w, r, "week.html")
}

// renderWeek renders this week with template name, which is the whole page or a fragment.
func (a *app) renderWeek(w http.ResponseWriter, r *http.Request, name string) {
	view, err := a.thisWeek(r.Context())
	if err != nil {
		slog.Error("read this week", "err", err)
		http.Error(w, "Could not read the training data. Check the server log.", http.StatusInternalServerError)
		return
	}
	view.CSRF = tokenOf(r.Context()).CSRF()
	render(w, http.StatusOK, name, view)
}

func (a *app) thisWeek(ctx context.Context) (weekView, error) {
	today := a.Clock.Today()
	week := diary.WeekOf(today)
	list, err := a.Store.ActivitiesBetween(ctx, week.Monday, week.Sunday())
	if err != nil {
		return weekView{}, fmt.Errorf("read the activities of the week of %s: %w", week.Monday, err)
	}
	st, err := a.Store.SyncState(ctx)
	if err != nil {
		return weekView{}, err
	}
	h := garminsync.HealthOf(st, today)
	h.LastSuccess, h.FailedAt = h.LastSuccess.In(a.Clock.Home), h.FailedAt.In(a.Clock.Home)
	return weekView{Week: week, Activities: list, Totals: diary.Sum(list), Health: h}, nil
}

func render(w http.ResponseWriter, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := pages.ExecuteTemplate(w, name, data); err != nil {
		slog.Error("render a page", "template", name, "err", err)
	}
}

// hoursMinutes writes a duration as h:mm, rounded to the minute.
func hoursMinutes(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	return fmt.Sprintf("%d:%02d", m/60, m%60)
}

// kilometres writes metres as kilometres with two decimals.
func kilometres(m float64) string {
	return fmt.Sprintf("%.2f", math.Round(m/10)/100)
}
