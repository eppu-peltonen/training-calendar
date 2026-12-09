package web

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
)

// iconSizes are the sizes, in pixels, the app's icon is served in: 180 for the iPhone's home
// screen, 192 and 512 for the manifest.
var iconSizes = []int{180, 192, 512}

// handleInstall serves what installs the app on a phone's home screen: the web app manifest,
// its icons and the service worker. None needs a login, since a phone fetches them without the
// session.
func handleInstall(mux *http.ServeMux, static fs.FS) {
	mux.HandleFunc("GET /manifest.webmanifest", webManifest)
	// The service worker is served from the root, as it may only cache what is under its own
	// path. A browser checks it for a new version on every visit.
	mux.HandleFunc("GET /sw.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, static, "sw.js")
	})
	for _, size := range iconSizes {
		png := appIcon(size)
		mux.HandleFunc(fmt.Sprintf("GET /icon-%d.png", size), func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Cache-Control", "public, max-age=86400")
			if _, err := w.Write(png); err != nil {
				slog.Debug("send the icon", "err", err)
			}
		})
	}
}

type manifest struct {
	Name      string         `json:"name"`
	ShortName string         `json:"short_name"`
	Lang      string         `json:"lang"`
	StartURL  string         `json:"start_url"`
	Scope     string         `json:"scope"`
	Display   string         `json:"display"`
	Icons     []manifestIcon `json:"icons"`
}

type manifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose"`
}

// webManifest describes the app to a phone that installs it: its name in the user's language,
// that it opens this week full screen, and its icons.
func webManifest(w http.ResponseWriter, r *http.Request) {
	lang := lookOf(r).lang
	name, err := msg("app.name").in(lang)
	if err != nil {
		failed(w, r, "name the app", err)
		return
	}
	m := manifest{Name: name, ShortName: name, Lang: lang.Code(), StartURL: "/", Scope: "/", Display: "standalone"}
	for _, size := range iconSizes {
		m.Icons = append(m.Icons, manifestIcon{
			Src:     fmt.Sprintf("/icon-%d.png", size),
			Sizes:   fmt.Sprintf("%dx%d", size, size),
			Type:    "image/png",
			Purpose: "any maskable", // the icon keeps its drawing inside a maskable icon's safe zone
		})
	}
	w.Header().Set("Content-Type", "application/manifest+json")
	w.Header().Add("Vary", "Cookie, Accept-Language")
	if err := json.NewEncoder(w).Encode(m); err != nil {
		slog.Debug("send the manifest", "err", err)
	}
}
