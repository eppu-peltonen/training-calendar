package web

import (
	"net/http"
	"time"

	"training-calendar/internal/locale"
)

// theme is the colour scheme the user picked in the settings.
type theme int

const (
	themeSystem theme = iota // follow the system's light or dark appearance
	themeLight
	themeDark
)

// themes are the choices of theme, in the order the settings list them.
var themes = []theme{themeSystem, themeLight, themeDark}

// themeCodes are how a theme is written in its cookie, and in the data-theme attribute the
// stylesheet reads for the themes that override the system.
var themeCodes = map[theme]string{themeSystem: "system", themeLight: "light", themeDark: "dark"}

// themeAttr is the page's data-theme attribute for a theme, or "" for one that follows the
// system and so needs none.
func themeAttr(t theme) string {
	if t == themeSystem {
		return ""
	}
	return themeCodes[t]
}

func parseTheme(code string) (theme, bool) {
	for t, c := range themeCodes {
		if c == code {
			return t, true
		}
	}
	return themeSystem, false
}

// look is how the user has the app speak and look: the settings that the pages are written
// with.
type look struct {
	lang  locale.Lang
	theme theme
}

// looks are all the looks, each of which has its own set of templates.
func looks() []look {
	var all []look
	for _, l := range locale.Langs {
		for _, t := range themes {
			all = append(all, look{lang: l, theme: t})
		}
	}
	return all
}

// The cookies that keep the settings. They are not secret and need no session: the login page
// speaks the user's language too.
const (
	langCookie  = "lang"
	themeCookie = "theme"
	// settingsLifetime is how long the browser keeps the settings.
	settingsLifetime = 5 * 365 * 24 * time.Hour
)

// lookOf reads the look the request asks for: its settings cookies, and without a language
// cookie the browser's languages.
func lookOf(r *http.Request) look {
	lk := look{lang: locale.Preferred(r.Header.Get("Accept-Language"))}
	if c, err := r.Cookie(langCookie); err == nil {
		if l, ok := locale.ParseLang(c.Value); ok {
			lk.lang = l
		}
	}
	if c, err := r.Cookie(themeCookie); err == nil {
		lk.theme, _ = parseTheme(c.Value)
	}
	return lk
}

// keep sets the cookies that keep the look for the requests to come.
func (lk look) keep(w http.ResponseWriter, r *http.Request) {
	for name, value := range map[string]string{langCookie: lk.lang.Code(), themeCookie: themeCodes[lk.theme]} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    value,
			Path:     "/",
			MaxAge:   int(settingsLifetime.Seconds()),
			HttpOnly: true,
			Secure:   r.TLS != nil,
			SameSite: http.SameSiteLaxMode,
		})
	}
}
