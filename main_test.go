package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeAcceptsTheHashThatHashPasswordPrints(t *testing.T) {
	var out bytes.Buffer
	if err := hashPassword(strings.NewReader("a long password for the server\n"), &out); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOGIN_PASSWORD_HASH", strings.TrimSpace(out.String()))
	t.Setenv("GARMIN_API_KEY", "key")
	t.Setenv("GARMIN_KEY_EXPIRES", "2027-11-30")
	t.Setenv("DB_PATH", filepath.Join("data", "app.db"))

	cfg, err := serveConfigFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.password.Matches("a long password for the server") {
		t.Error("the configured hash does not match the password it was made from")
	}
	if cfg.keyExpires.String() != "2027-11-30" || cfg.snapshotDir != filepath.Join("data", "snapshots") || cfg.domain != "" {
		t.Errorf("config = %+v", cfg)
	}
}

func TestServeSaysWhichSettingIsMissing(t *testing.T) {
	var out bytes.Buffer
	if err := hashPassword(strings.NewReader("a long password for the server"), &out); err != nil {
		t.Fatal(err)
	}
	full := map[string]string{
		"GARMIN_API_KEY":      "key",
		"LOGIN_PASSWORD_HASH": strings.TrimSpace(out.String()),
		"GARMIN_KEY_EXPIRES":  "2027-11-30",
	}
	for missing := range full {
		t.Run(missing, func(t *testing.T) {
			for name, value := range full {
				if name == missing {
					value = ""
				}
				t.Setenv(name, value)
			}
			if _, err := serveConfigFromEnv(); err == nil || !strings.Contains(err.Error(), "set "+missing) {
				t.Errorf("without %s: error %v, want it to say to set it", missing, err)
			}
		})
	}
}
