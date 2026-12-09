package web_test

import (
	"math"
	"os"
	"regexp"
	"strconv"
	"testing"
)

// colourRole finds an M3 colour role in the stylesheet, written as light-dark(light, dark).
var colourRole = regexp.MustCompile(`--md-sys-color-([a-z-]+):\s*light-dark\(#([0-9a-f]{6}),\s*#([0-9a-f]{6})\);`)

// m3Roles are every colour role of an M3 scheme.
var m3Roles = []string{
	"primary", "on-primary", "primary-container", "on-primary-container", "inverse-primary",
	"secondary", "on-secondary", "secondary-container", "on-secondary-container",
	"tertiary", "on-tertiary", "tertiary-container", "on-tertiary-container",
	"error", "on-error", "error-container", "on-error-container",
	"primary-fixed", "primary-fixed-dim", "on-primary-fixed", "on-primary-fixed-variant",
	"secondary-fixed", "secondary-fixed-dim", "on-secondary-fixed", "on-secondary-fixed-variant",
	"tertiary-fixed", "tertiary-fixed-dim", "on-tertiary-fixed", "on-tertiary-fixed-variant",
	"background", "on-background", "surface", "on-surface", "surface-variant", "on-surface-variant",
	"surface-dim", "surface-bright", "surface-container-lowest", "surface-container-low",
	"surface-container", "surface-container-high", "surface-container-highest", "surface-tint",
	"inverse-surface", "inverse-on-surface", "outline", "outline-variant", "shadow", "scrim",
}

// textPairs are the roles M3 sets text in, each with a role it sets that text on.
var textPairs = [][2]string{
	{"on-primary", "primary"},
	{"on-primary-container", "primary-container"},
	{"on-secondary", "secondary"},
	{"on-secondary-container", "secondary-container"},
	{"on-tertiary", "tertiary"},
	{"on-tertiary-container", "tertiary-container"},
	{"on-error", "error"},
	{"on-error-container", "error-container"},
	{"on-primary-fixed", "primary-fixed"},
	{"on-primary-fixed-variant", "primary-fixed"},
	{"on-secondary-fixed", "secondary-fixed"},
	{"on-secondary-fixed-variant", "secondary-fixed"},
	{"on-tertiary-fixed", "tertiary-fixed"},
	{"on-tertiary-fixed-variant", "tertiary-fixed"},
	{"on-background", "background"},
	{"on-surface", "surface"},
	{"on-surface", "surface-dim"},
	{"on-surface", "surface-bright"},
	{"on-surface", "surface-container-lowest"},
	{"on-surface", "surface-container-low"},
	{"on-surface", "surface-container"},
	{"on-surface", "surface-container-high"},
	{"on-surface", "surface-container-highest"},
	{"on-surface-variant", "surface"},
	{"on-surface-variant", "surface-variant"},
	{"on-surface-variant", "surface-container-low"},
	{"on-surface-variant", "surface-container"},
	{"on-surface-variant", "surface-container-highest"},
	{"primary", "surface"},
	{"error", "surface"},
	{"inverse-on-surface", "inverse-surface"},
	{"inverse-primary", "inverse-surface"},
}

func TestColourRolesMeetWCAGAAInBothThemes(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	themes := map[string]map[string]string{"light": {}, "dark": {}}
	for _, m := range colourRole.FindAllStringSubmatch(string(css), -1) {
		themes["light"][m[1]], themes["dark"][m[1]] = m[2], m[3]
	}
	for name, roles := range themes {
		for _, role := range m3Roles {
			if _, ok := roles[role]; !ok {
				t.Errorf("the %s theme lacks the colour role %s", name, role)
			}
		}
		for _, p := range textPairs {
			fg, bg := roles[p[0]], roles[p[1]]
			if fg == "" || bg == "" {
				continue // reported as a missing role
			}
			if ratio := contrast(t, fg, bg); ratio < 4.5 {
				t.Errorf("%s theme: %s #%s on %s #%s has contrast %.2f:1; WCAG AA needs 4.5:1",
					name, p[0], fg, p[1], bg, ratio)
			}
		}
	}
}

// contrast is WCAG 2's contrast ratio of two sRGB colours written as rrggbb.
func contrast(t *testing.T, a, b string) float64 {
	t.Helper()
	la, lb := luminance(t, a), luminance(t, b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

// luminance is WCAG 2's relative luminance of an sRGB colour written as rrggbb.
func luminance(t *testing.T, hex string) float64 {
	t.Helper()
	weights := [3]float64{0.2126, 0.7152, 0.0722}
	var l float64
	for i, w := range weights {
		v, err := strconv.ParseUint(hex[2*i:2*i+2], 16, 8)
		if err != nil {
			t.Fatalf("colour %q: %v", hex, err)
		}
		c := float64(v) / 255
		if c <= 0.04045 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		l += w * c
	}
	return l
}

func TestContrastOfBlackOnWhiteIs21(t *testing.T) {
	if got := contrast(t, "000000", "ffffff"); math.Abs(got-21) > 1e-9 {
		t.Errorf("contrast of black on white = %v, want 21", got)
	}
}
