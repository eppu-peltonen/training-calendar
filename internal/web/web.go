// Package web serves the training diary as server-rendered HTML for htmx, in Finnish or
// English and a light or dark theme as the user's settings say. Every page and fragment needs
// a login, except the login page, the static files and what installs the app on a phone's
// home screen.
package web

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"sync"

	"training-calendar/internal/auth"
	"training-calendar/internal/diary"
	"training-calendar/internal/garminsync"
	"training-calendar/internal/store"
)

//go:embed templates/*.html
var templateFiles embed.FS

//go:embed static
var staticFiles embed.FS

// pages are the templates written for each look, whose functions write in its language.
var pages = func() map[look]*template.Template {
	sets := make(map[look]*template.Template)
	for _, lk := range looks() {
		sets[lk] = template.Must(template.New("").Funcs(funcsFor(lk)).ParseFS(templateFiles, "templates/*.html"))
	}
	return sets
}()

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
	private.HandleFunc("GET /{$}", a.thisWeekPage)
	private.HandleFunc("GET /week/{date}", a.weekPage)
	private.HandleFunc("GET /week/{date}/sports", a.weekSports)
	private.HandleFunc("GET /month/{month}", a.monthPage)
	private.HandleFunc("GET /month/{month}/sports", a.monthSports)
	private.HandleFunc("GET /year/{year}", a.yearPage)
	private.HandleFunc("POST /sync", a.sync)
	private.HandleFunc("GET /day/{date}", a.dayPage)
	private.HandleFunc("GET /activity/{id}", a.sessionPage)
	private.HandleFunc("POST /activity/{id}/note", a.saveNote)
	private.HandleFunc("POST /activity/{id}/excluded", a.setExcluded)
	private.HandleFunc("GET /plan/new", a.newPlanDialog)
	private.HandleFunc("POST /plan", a.addPlan)
	private.HandleFunc("GET /plan/{id}", a.editPlanDialog)
	private.HandleFunc("POST /plan/{id}", a.savePlan)
	private.HandleFunc("POST /plan/{id}/move", a.movePlan)
	private.HandleFunc("POST /plan/{id}/match", a.setPlanMatch)
	private.HandleFunc("POST /plan/{id}/delete", a.deletePlan)
	private.HandleFunc("GET /week/{date}/copy", a.copyWeekDialog)
	private.HandleFunc("POST /week/{date}/copy", a.copyWeek)
	private.HandleFunc("GET /settings", a.settingsPage)
	private.HandleFunc("POST /settings", saveSettings)
	private.HandleFunc("POST /logout", a.logout)

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	handleInstall(mux, static)
	mux.HandleFunc("GET /login", a.loginPage)
	mux.HandleFunc("POST /login", a.login)
	mux.Handle("/", a.requireLogin(private))
	return mux
}

// health decides what to tell the user about syncing, with its times where the user lives.
func (a *app) health(ctx context.Context) (garminsync.Health, error) {
	st, err := a.Store.SyncState(ctx)
	if err != nil {
		return garminsync.Health{}, fmt.Errorf("read the sync state: %w", err)
	}
	h := garminsync.HealthOf(st, a.Clock.Today())
	h.LastSuccess, h.FailedAt = h.LastSuccess.In(a.Clock.Home), h.FailedAt.In(a.Clock.Home)
	return h, nil
}

// destinations is what the navigation bar needs to lead to the views: the period each opens
// to, and which of them is open.
func (a *app) destinations(at destination) navBar {
	today := a.Clock.Today()
	return navBar{At: at, ThisMonth: diary.MonthOf(today), ThisYear: diary.YearOf(today)}
}

// render answers with the template name written in the look the request asks for.
func render(w http.ResponseWriter, r *http.Request, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Add("Vary", "Cookie, Accept-Language")
	w.WriteHeader(status)
	if err := pages[lookOf(r)].ExecuteTemplate(w, name, data); err != nil {
		slog.Error("render a page", "template", name, "err", err)
	}
}

// failed answers a request whose data could not be read or written, logging what it could
// not do and why.
func failed(w http.ResponseWriter, r *http.Request, what string, err error) {
	slog.Error(what, "err", err)
	refuse(w, r, http.StatusInternalServerError, msg("error.data"))
}
