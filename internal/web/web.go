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

var pages = template.Must(template.New("").Funcs(formats).ParseFS(templateFiles, "templates/*.html"))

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

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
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

func render(w http.ResponseWriter, status int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := pages.ExecuteTemplate(w, name, data); err != nil {
		slog.Error("render a page", "template", name, "err", err)
	}
}

// failed answers a request whose data could not be read or written, logging why.
func failed(w http.ResponseWriter, what string, err error) {
	slog.Error(what, "err", err)
	http.Error(w, "Could not "+what+". Check the server log.", http.StatusInternalServerError)
}
