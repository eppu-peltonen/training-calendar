package web_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"training-calendar/internal/diary"
)

// loginFrom tries pw from the connection address remote with the given extra headers.
func (a testApp) loginFrom(remote string, pw string, headers map[string]string) *http.Response {
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(url.Values{"password": {pw}}.Encode()))
	req.RemoteAddr = remote
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return a.do(req).Result()
}

func sessionCookie(t *testing.T, resp *http.Response) *http.Cookie {
	t.Helper()
	for _, c := range resp.Cookies() {
		if c.Name == "session" {
			return c
		}
	}
	t.Fatalf("no session cookie: status %d", resp.StatusCode)
	return nil
}

func TestCookieIsSecureBehindTheLocalHTTPSProxy(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	https := map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-For": "203.0.113.7"}

	if c := sessionCookie(t, app.loginFrom("127.0.0.1:50000", password, https)); !c.Secure {
		t.Error("login through the local proxy over HTTPS: cookie not Secure")
	}
	if c := sessionCookie(t, app.loginFrom("[::1]:50000", password, https)); !c.Secure {
		t.Error("login through the local proxy on ::1 over HTTPS: cookie not Secure")
	}
	if c := sessionCookie(t, app.loginFrom("127.0.0.1:50000", password, nil)); c.Secure {
		t.Error("plain HTTP on localhost: cookie Secure, so the browser would drop it")
	}
	if c := sessionCookie(t, app.loginFrom("198.51.100.9:50000", password, https)); c.Secure {
		t.Error("a remote client's own X-Forwarded-Proto was trusted")
	}
}

func TestLoginLimitCountsEachClientBehindTheLocalProxy(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	from := func(client string) map[string]string {
		// What the client sent first, then what the proxy added: only the last entry counts.
		return map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-For": "10.9.9.9, " + client}
	}
	for range 5 {
		app.loginFrom("127.0.0.1:50000", "not the password at all", from("203.0.113.7"))
	}

	if resp := app.loginFrom("127.0.0.1:50000", password, from("203.0.113.7")); resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("sixth attempt from the same client: status %d, want 429", resp.StatusCode)
	}
	if resp := app.loginFrom("127.0.0.1:50000", password, from("203.0.113.8")); resp.StatusCode != http.StatusSeeOther {
		t.Errorf("another client behind the same proxy: status %d, want a login", resp.StatusCode)
	}
}

func TestRemoteClientCannotDodgeTheLoginLimitWithForwardedFor(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	for i := range 5 {
		app.loginFrom("198.51.100.9:50000", "not the password at all", map[string]string{"X-Forwarded-For": fmt.Sprintf("203.0.113.%d", i+1)})
	}

	resp := app.loginFrom("198.51.100.9:50000", password, map[string]string{"X-Forwarded-For": "203.0.113.99"})
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Errorf("sixth attempt from one address with made-up X-Forwarded-For: status %d, want 429", resp.StatusCode)
	}
}
