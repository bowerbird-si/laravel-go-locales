package locales

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// IsInstalled reads the language directory only for a code its list can hold: a canonical code,
// a code an alias is configured for, the current or the fallback locale, or a numeral where one
// of those is one. Any other string, whatever a request holds, costs no reading.
func TestIsInstalledReadsOnlyForACodeItsListCanHold(t *testing.T) {
	reads := 0
	readDir = func(name string) ([]os.DirEntry, error) {
		reads++
		return os.ReadDir(name)
	}
	t.Cleanup(func() { readDir = os.ReadDir })

	root := t.TempDir()
	lang := filepath.Join(root, "lang")
	put := func(parts ...string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(parts[:len(parts)-1]...), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(parts...), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(lang, "en.json")
	put(lang, "fr.json")
	put(lang, "vendor", "pkg", "nl.json")
	// fr is installed as "01", the code configured for it, which is the alias of de.
	chained := Aliases{{Canonical: "01", Alias: "fr"}, {Canonical: "de", Alias: "01"}}
	ctx := t.Context()

	aliased := New(Application{Locale: "en", FallbackLocale: "en", LangPath: lang}, chained)
	for code, want := range map[string]bool{"fr": true, "en": true, "nl": true, "1": true, "1.0": true, "01": false, "de": false} {
		reads = 0
		if got := aliased.IsInstalled(ctx, code); got != want {
			t.Errorf("IsInstalled of %q gives %v, want %v", code, got, want)
		}
		if reads == 0 {
			t.Errorf("IsInstalled of %q reads no directory", code)
		}
	}
	for _, code := range []string{"xx", "fr.json", "1a", "../data/en", strings.Repeat("x", 1<<16)} {
		reads = 0
		if aliased.IsInstalled(ctx, code) {
			t.Errorf("IsInstalled of %.20q gives true", code)
		}
		if reads != 0 {
			t.Errorf("IsInstalled of %.20q reads %d directories, want none", code, reads)
		}
	}

	// A numeral is read only where a configured code or an alias is one: the current and the
	// fallback locale are a canonical code, or such a configured code. The current locale is
	// "01" here, the code configured for fr.
	plain := New(Application{Locale: "en", FallbackLocale: "en", LangPath: lang}, nil)
	if reads = 0; plain.IsInstalled(ctx, "1") || reads != 0 {
		t.Errorf("IsInstalled of a numeral reads %d directories with no numeral configured", reads)
	}
	current := New(Application{Locale: "fr", FallbackLocale: "en", LangPath: lang}, chained)
	for code, want := range map[string]bool{"1": true, "01": false, "10": false} {
		reads = 0
		if got := current.IsInstalled(ctx, code); got != want {
			t.Errorf("IsInstalled of %q gives %v with the current locale 01, want %v", code, got, want)
		}
		if reads == 0 {
			t.Errorf("IsInstalled of %q with the current locale 01 reads no directory", code)
		}
	}
}
