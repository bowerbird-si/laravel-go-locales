package fspath_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bowerbird-si/laravel-go-locales/internal/fspath"
)

// A path is resolved as PHP's realpath() resolves it: `..` counts after the links before it were
// resolved, and a component that doesn't exist makes the path fail. The answers are PHP 8.5.12's,
// run against the same directories.
func TestResolveAppliesDotDotAfterTheLinks(t *testing.T) {
	base := t.TempDir()
	mkdir := func(parts ...string) string {
		t.Helper()
		dir := filepath.Join(parts...)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	lang := mkdir(base, "lang")
	mkdir(base, "actual", "child")
	outside := t.TempDir()
	for _, link := range [][2]string{{filepath.Join(base, "in"), filepath.Join(base, "actual", "child")}, {filepath.Join(base, "out"), outside}} {
		if err := os.Symlink(link[1], link[0]); err != nil {
			t.Skipf("links aren't available: %v", err)
		}
	}
	if err := os.WriteFile(filepath.Join(base, "afile"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(base)

	// The same path, absolute and relative, and spelled with a link followed by `..`.
	absolute := func(path string) string { return base + string(filepath.Separator) + path }
	for _, answer := range []struct{ path, want string }{
		{"lang", lang},
		{"lang/../lang", lang},
		{"./lang/", lang},
		{"in", filepath.Join(base, "actual", "child")},
		{"in/..", filepath.Join(base, "actual")},
		{"in/../..", base},
		{"out/..", filepath.Dir(outside)},
		{absolute("lang/../lang"), lang},
		{absolute("in/.."), filepath.Join(base, "actual")},
	} {
		got, err := fspath.Resolve(answer.path)
		if err != nil || got != answer.want {
			t.Errorf("Resolve(%q) gives %q, %v; want %q", answer.path, got, err, answer.want)
		}
	}
	for _, path := range []string{"missing", "missing/../lang", "lang/missing/../lang", "afile/x", "lang/en.json/.."} {
		if got, err := fspath.Resolve(path); err == nil {
			t.Errorf("Resolve(%q) gives %q, want an error", path, got)
		}
	}
	if got, err := fspath.Resolve("afile"); err != nil || got != filepath.Join(base, "afile") {
		t.Errorf("Resolve of a file gives %q, %v; want the file", got, err)
	}
}
