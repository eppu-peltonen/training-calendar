package web_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"training-calendar/internal/diary"
)

func TestManifestOpensTheAppFullScreenWithIcons(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	req := httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil)
	req.AddCookie(&http.Cookie{Name: "lang", Value: "fi"})

	rec := app.do(req) // the phone fetches it without the session
	var m struct {
		Name     string `json:"name"`
		StartURL string `json:"start_url"`
		Display  string `json:"display"`
		Icons    []struct {
			Src   string `json:"src"`
			Sizes string `json:"sizes"`
		} `json:"icons"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("GET /manifest.webmanifest: status %d, %v:\n%s", rec.Code, err, rec.Body)
	}
	if m.Name != "Treenikalenteri" || m.StartURL != "/" || m.Display != "standalone" || len(m.Icons) == 0 {
		t.Errorf("manifest = %+v, want the Finnish name, opening / standalone, with icons", m)
	}
	for _, icon := range m.Icons {
		img := app.do(httptest.NewRequest(http.MethodGet, icon.Src, nil))
		decoded, err := png.Decode(bytes.NewReader(img.Body.Bytes()))
		if err != nil {
			t.Errorf("icon %s: status %d, %v", icon.Src, img.Code, err)
			continue
		}
		if b := decoded.Bounds(); fmt.Sprintf("%dx%d", b.Dx(), b.Dy()) != icon.Sizes {
			t.Errorf("icon %s is %dx%d, the manifest says %s", icon.Src, b.Dx(), b.Dy(), icon.Sizes)
		}
	}
}

func TestServiceWorkerCachesOnlyStaticFiles(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))

	rec := app.do(httptest.NewRequest(http.MethodGet, "/sw.js", nil)) // served from the root, without login
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
		t.Fatalf("GET /sw.js: status %d, type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	wantAll(t, "the service worker", rec.Body.String(), `startsWith("/static/")`, "respondWith")
}

func TestPagesInstallOnTheHomeScreen(t *testing.T) {
	app := syncedApp(t, diary.NewDate(2026, time.December, 3))
	login := app.do(httptest.NewRequest(http.MethodGet, "/login", nil)).Body.String()

	for name, page := range map[string]string{"the week": app.get(t, "/"), "the login": login} {
		wantAll(t, name, page,
			`<link rel="manifest" href="/manifest.webmanifest">`,
			`<link rel="apple-touch-icon" href="/icon-180.png">`,
			`<meta name="apple-mobile-web-app-capable" content="yes">`,
			`<script src="/static/install.js" defer></script>`,
		)
	}
	wantAll(t, "the script", app.get(t, "/static/install.js"), `serviceWorker.register("/sw.js")`)
}
