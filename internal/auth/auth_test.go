package auth_test

import (
	"strings"
	"testing"
	"time"

	"training-calendar/internal/auth"
)

const password = "correct horse battery staple"

func TestHashMatchesOnlyItsPasswordAfterARoundTrip(t *testing.T) {
	h, err := auth.NewHash(password)
	if err != nil {
		t.Fatal(err)
	}
	s := h.String()
	if !strings.HasPrefix(s, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Errorf("hash = %s, want argon2id in PHC form", s)
	}
	parsed, err := auth.ParseHash(s)
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Matches(password) {
		t.Error("the parsed hash does not match its password")
	}
	if parsed.Matches(password+"!") || parsed.Matches("") {
		t.Error("the parsed hash matches another password")
	}
}

func TestShortPasswordsAreRefused(t *testing.T) {
	if _, err := auth.NewHash("short password"); err == nil {
		t.Error("a 14-character password was accepted")
	}
}

func TestMalformedHashesAreRefused(t *testing.T) {
	for _, s := range []string{
		"",
		"plain text",
		"$argon2i$v=19$m=65536,t=3,p=4$c2FsdA$a2V5",
		"$argon2id$v=19$m=65536,t=3,p=4$c2FsdA$",
		"$argon2id$v=19$m=65536,t=0,p=4$c2FsdA$a2V5",
	} {
		if _, err := auth.ParseHash(s); err == nil {
			t.Errorf("ParseHash(%q) succeeded", s)
		}
	}
	if (auth.Hash{}).Matches("") {
		t.Error("the zero hash matches the empty password")
	}
}

func TestTokensAreRandomAndTheirIDAndCSRFDiffer(t *testing.T) {
	a, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if a == b || len(a) < 40 {
		t.Errorf("tokens %q and %q are not long random strings", a, b)
	}
	if a.ID() == string(a) || a.ID() == a.CSRF() || a.ID() == b.ID() {
		t.Error("a session id must be a hash of the token, different from its CSRF token")
	}
	if !a.CSRFMatches(a.CSRF()) || a.CSRFMatches(b.CSRF()) || a.CSRFMatches("") {
		t.Error("CSRFMatches accepts the wrong token")
	}
}

func TestLimiterLocksOutAfterFiveFailuresUntilTheWindowPasses(t *testing.T) {
	l := auth.NewLimiter()
	start := time.Date(2026, time.December, 8, 12, 0, 0, 0, time.UTC)
	for i := range 5 {
		if !l.Allowed("1.2.3.4", start) {
			t.Fatalf("refused after %d failures", i)
		}
		l.Failed("1.2.3.4", start.Add(time.Duration(i)*time.Second))
	}
	if l.Allowed("1.2.3.4", start.Add(time.Minute)) {
		t.Error("allowed a sixth try within the window")
	}
	if !l.Allowed("5.6.7.8", start.Add(time.Minute)) {
		t.Error("another client was refused")
	}
	if !l.Allowed("1.2.3.4", start.Add(auth.LockoutWindow)) {
		t.Error("still refused after the window passed")
	}
}

func TestSuccessForgetsFailures(t *testing.T) {
	l := auth.NewLimiter()
	now := time.Date(2026, time.December, 8, 12, 0, 0, 0, time.UTC)
	for range 4 {
		l.Failed("1.2.3.4", now)
	}
	l.Succeeded("1.2.3.4")
	for range 4 {
		l.Failed("1.2.3.4", now)
	}
	if !l.Allowed("1.2.3.4", now) {
		t.Error("failures before a success still count")
	}
}
