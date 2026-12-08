// Package web serves the training diary as server-rendered HTML.
package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"math"
	"net/http"
	"time"

	"training-calendar/internal/diary"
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
}).ParseFS(templateFiles, "templates/*.html"))

// New returns the app's routes. today gives the current date where the user lives.
func New(activities *store.Store, today func() diary.Date) http.Handler {
	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err) // the embedded directory is part of the build
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(static)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		week := diary.WeekOf(today())
		list, err := activities.ActivitiesBetween(r.Context(), week.Monday, week.Sunday())
		if err != nil {
			slog.Error("read the week's activities", "week", week.Monday, "err", err)
			http.Error(w, "Could not read the training data. Check the server log.", http.StatusInternalServerError)
			return
		}
		page := weekPage{Week: week, Activities: list, Totals: diary.Sum(list)}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := pages.ExecuteTemplate(w, "week.html", page); err != nil {
			slog.Error("render the week page", "err", err)
		}
	})
	return mux
}

type weekPage struct {
	Week       diary.Week
	Activities []diary.Activity
	Totals     diary.Totals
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
