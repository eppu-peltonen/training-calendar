package web

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"training-calendar/internal/locale"
)

var (
	// templateKeys finds the keys templates write with {{t "key"}} and {{plural "key" n}}.
	templateKeys = regexp.MustCompile(`\b(t|plural) "([a-z][a-z0-9.-]*)"`)
	// codeKeys finds the keys code chooses with msg("key") and plural("key", n).
	codeKeys = regexp.MustCompile(`\b(msg|plural)\("([a-z][a-z0-9.-]*)"`)
	verbs    = regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)
)

// usedKeys are the message keys the templates and the package's code use, each plural key as
// its two forms.
func usedKeys(t *testing.T) map[string]bool {
	t.Helper()
	used := make(map[string]bool)
	add := func(re *regexp.Regexp, src []byte) {
		for _, m := range re.FindAllSubmatch(src, -1) {
			if kind, key := string(m[1]), string(m[2]); kind == "plural" {
				used[key+".one"], used[key+".other"] = true, true
			} else {
				used[key] = true
			}
		}
	}
	err := fs.WalkDir(templateFiles, "templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		src, err := fs.ReadFile(templateFiles, path)
		add(templateKeys, src)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	code, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range code {
		if !strings.HasSuffix(path, "_test.go") {
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			add(codeKeys, src)
		}
	}
	if len(used) < 100 {
		t.Fatalf("found only %d message keys in use; the patterns that find them no longer match", len(used))
	}
	return used
}

func TestEveryKeyInUseHasAMessageInEveryLanguage(t *testing.T) {
	used := usedKeys(t)
	for _, lang := range locale.Langs {
		for key := range used {
			if _, ok := messages[lang][key]; !ok {
				t.Errorf("the %s messages lack %q", lang.Code(), key)
			}
		}
		for key := range messages[lang] {
			if !used[key] {
				t.Errorf("the %s message %q is not used; remove it, or use it", lang.Code(), key)
			}
		}
	}
}

func TestMessagesFillTheSameVerbsInEveryLanguage(t *testing.T) {
	for key, en := range messages[locale.English] {
		want := verbs.FindAllString(en, -1)
		for _, lang := range locale.Langs {
			if got := verbs.FindAllString(messages[lang][key], -1); !slices.Equal(got, want) {
				t.Errorf("the %s message %q has the verbs %q; English has %q", lang.Code(), key, got, want)
			}
		}
	}
}

func TestAMissingKeyIsAnError(t *testing.T) {
	if _, err := msg("no.such-key").in(locale.Finnish); err == nil {
		t.Error("a message with a key no language has was written without an error")
	}
}
