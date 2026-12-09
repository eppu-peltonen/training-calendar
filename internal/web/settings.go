package web

import (
	"net/http"

	"training-calendar/internal/locale"
)

// settingsView is the settings page: the interface language and the theme.
type settingsView struct {
	navBar
	CSRF     string
	Settings []setting
}

// setting is one of the settings, with its choices; Name is the form field that posts it.
type setting struct {
	Name    string
	Label   message
	Choices []choice
}

// choice is one of the options of a setting.
type choice struct {
	Value    string // what the form posts
	Label    message
	Selected bool
}

var (
	langLabels = map[locale.Lang]message{
		locale.Finnish: msg("settings.lang-fi"),
		locale.English: msg("settings.lang-en"),
	}
	themeLabels = map[theme]message{
		themeSystem: msg("settings.theme-system"),
		themeLight:  msg("settings.theme-light"),
		themeDark:   msg("settings.theme-dark"),
	}
)

func (a *app) settingsPage(w http.ResponseWriter, r *http.Request) {
	lk := lookOf(r)
	lang := setting{Name: langCookie, Label: msg("settings.lang")}
	for _, l := range locale.Langs {
		lang.Choices = append(lang.Choices, choice{Value: l.Code(), Label: langLabels[l], Selected: l == lk.lang})
	}
	th := setting{Name: themeCookie, Label: msg("settings.theme")}
	for _, t := range themes {
		th.Choices = append(th.Choices, choice{Value: themeCodes[t], Label: themeLabels[t], Selected: t == lk.theme})
	}
	render(w, r, http.StatusOK, "settings.html", settingsView{
		navBar:   a.destinations(toSettings),
		CSRF:     tokenOf(r.Context()).CSRF(),
		Settings: []setting{lang, th},
	})
}

// saveSettings keeps the language and theme the form posts, and has htmx reload the page so
// it shows in them.
func saveSettings(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	lang, langOK := locale.ParseLang(r.PostFormValue(langCookie))
	th, themeOK := parseTheme(r.PostFormValue(themeCookie))
	if !langOK || !themeOK {
		refuse(w, r, http.StatusBadRequest, msg("settings.problem"))
		return
	}
	look{lang: lang, theme: th}.keep(w, r)
	w.Header().Set("HX-Refresh", "true")
	w.WriteHeader(http.StatusOK)
}
