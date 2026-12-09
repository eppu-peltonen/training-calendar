package web

import (
	"context"
	"log/slog"
	"net/http"

	"training-calendar/internal/auth"
)

const (
	sessionCookie = "session"
	// csrfHeader carries the session's CSRF token on every request that changes something;
	// pages set it for htmx with hx-headers.
	csrfHeader = "X-CSRF-Token"
)

type tokenKey struct{}

// tokenOf returns the session token requireLogin found for the request.
func tokenOf(ctx context.Context) auth.Token {
	t, _ := ctx.Value(tokenKey{}).(auth.Token)
	return t
}

// requireLogin lets through only requests with a valid session, and of those only safe
// methods or requests that carry the session's CSRF token.
func (a *app) requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok, err := a.session(r)
		if err != nil {
			slog.Error("check the session", "err", err)
			refuse(w, r, http.StatusInternalServerError, msg("error.session"))
			return
		}
		if !ok {
			askToLogIn(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !token.CSRFMatches(r.Header.Get(csrfHeader)) {
			refuse(w, r, http.StatusForbidden, msg("error.csrf"))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), tokenKey{}, token)))
	})
}

func (a *app) session(r *http.Request) (auth.Token, bool, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return "", false, nil
	}
	token := auth.Token(c.Value)
	ok, err := a.Store.SessionValid(r.Context(), token.ID(), a.Clock.Now())
	return token, ok, err
}

// askToLogIn sends a browser to the login page. htmx gets 401, with a header that makes it
// load the login page instead of swapping in an error.
func askToLogIn(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/login")
		refuse(w, r, http.StatusUnauthorized, msg("error.log-in-first"))
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

type loginView struct {
	Problem message // its Key is "" when there is none
}

func (a *app) loginPage(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, "login.html", loginView{})
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if status, problem := a.checkPassword(clientOf(r), r.PostFormValue("password")); problem.Key != "" {
		render(w, r, status, "login.html", loginView{Problem: problem})
		return
	}
	token, err := auth.NewToken()
	if err == nil {
		err = a.Store.CreateSession(r.Context(), token.ID(), a.Clock.Now().Add(auth.SessionLifetime))
	}
	if err != nil {
		slog.Error("start a session", "err", err)
		refuse(w, r, http.StatusInternalServerError, msg("error.login"))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    string(token),
		Path:     "/",
		MaxAge:   int(auth.SessionLifetime.Seconds()),
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// logout ends the request's session and clears its cookie, then sends the browser to the
// login page; htmx follows the HX-Redirect header.
func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	if err := a.Store.EndSession(r.Context(), tokenOf(r.Context()).ID()); err != nil {
		slog.Error("end a session", "err", err)
		refuse(w, r, http.StatusInternalServerError, msg("error.logout"))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isHTTPS(r),
		SameSite: http.SameSiteLaxMode,
	})
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusOK)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// checkPassword decides a login attempt from client; problem's Key is "" when it may log in.
func (a *app) checkPassword(client, password string) (status int, problem message) {
	a.checking.Lock()
	defer a.checking.Unlock()
	now := a.Clock.Now()
	if !a.limiter.Allowed(client, now) {
		return http.StatusTooManyRequests, msg("login.problem-locked", int(auth.LockoutWindow.Minutes()))
	}
	if !a.Password.Matches(password) {
		a.limiter.Failed(client, now)
		return http.StatusUnauthorized, msg("login.problem-wrong")
	}
	a.limiter.Succeeded(client)
	return http.StatusOK, message{}
}
