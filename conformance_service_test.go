package locales_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-locales"
)

// --- locales 20.2.0 ---

// scenario is an application of the oracle: its locale, its fallback locale, its aliases and the
// entries of its language directory.
type scenario struct {
	name     string
	locale   string
	fallback string // empty when PHP's fallback locale is null
	aliases  locales.Aliases
	entries  []string
}

var scenarios = []scenario{
	{name: "plain", locale: "en", fallback: "en"},
	{name: "installed", locale: "fr", fallback: "de", entries: []string{
		"dir:en", "file:fr.json", "dir:de", "file:vendor/acme/nl.json", "file:vendor/acme/pt_BR.json",
		"dir:vendor/other", "file:sv.txt", "file:xx.json", "dir:foo", "file:.hidden.json",
		"dir:.dotdir", "file:sub/nl.json", "file:en.json.bak", "file:fr.json.bak",
	}},
	{name: "aliases", locale: "fr", fallback: "de_CH", entries: []string{
		"file:fr_FR.json", "file:de-CH.json", "file:pt-br.json", "file:de.json",
	}, aliases: locales.Aliases{
		{Canonical: "fr", Alias: "fr_FR"}, {Canonical: "de_CH", Alias: "de-CH"}, {Canonical: "pt_BR", Alias: "pt-br"},
	}},
	{name: "unknown", locale: "qwerty", fallback: "bar", entries: []string{"file:en.json"}},
	{name: "null-fallback", locale: "sv", entries: []string{"file:sv.json"}},
	{name: "info-display", locale: "de", fallback: "en", entries: []string{"file:de.json"}},
	{name: "all-installed", locale: "sv", fallback: "zu"},
	{name: "zero-locale", locale: "0", fallback: "en", entries: []string{"file:0"}},
	// Aliases that are other locales' codes, a code hidden behind an alias, and aliases that are
	// numbers: every method resolves its argument as PHP does, once more in DataService.
	{name: "overlapping", locale: "fr", fallback: "en", aliases: locales.Aliases{
		{Canonical: "fr", Alias: "de"}, {Canonical: "de", Alias: "fr"}, {Canonical: "pt", Alias: "pt_BR"},
	}, entries: []string{"file:fr.json", "file:de.json", "file:pt.json"}},
	{name: "shadowed", locale: "en", fallback: "en", aliases: locales.Aliases{{Canonical: "en", Alias: "fr"}},
		entries: []string{"file:en.json", "file:fr.json"}},
	{name: "numeric", locale: "fr", fallback: "en", aliases: locales.Aliases{
		{Canonical: "fr", Alias: "1"}, {Canonical: "en", Alias: "01"},
	}, entries: []string{"file:fr.json"}},
	// An alias that is the reserved display locale, and numbers next to text.
	{name: "native-alias", locale: "fr", fallback: "en", aliases: locales.Aliases{{Canonical: "fr", Alias: "_native"}},
		entries: []string{"file:fr.json"}},
	{name: "numeric-mixed", locale: "fr", fallback: "fr", aliases: locales.Aliases{
		{Canonical: "fr", Alias: "1"}, {Canonical: "en", Alias: "01"}, {Canonical: "de", Alias: "0a"},
	}, entries: []string{"file:de.json", "file:vendor/pkg/en.json"}},
}

// build makes the scenario's project in a fresh directory of its own, and returns its service.
func build(t *testing.T, sc scenario) *locales.Service {
	t.Helper()
	root := t.TempDir()
	lang := filepath.Join(root, "lang")
	mkdir(t, lang)
	entries := sc.entries
	if sc.name == "all-installed" {
		for _, locale := range locales.Values() {
			entries = append(entries, "file:"+locale.String()+".json")
		}
	}
	for _, entry := range entries {
		kind, path, _ := strings.Cut(entry, ":")
		target := filepath.Join(lang, filepath.FromSlash(path))
		if kind == "dir" {
			mkdir(t, target)
			continue
		}
		mkdir(t, filepath.Dir(target))
		if err := os.WriteFile(target, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app := locales.Application{Locale: sc.locale, FallbackLocale: sc.fallback, LangPath: lang, ProjectRoot: root}
	return locales.New(app, sc.aliases)
}

// mkdir makes a directory and everything above it.
func mkdir(t *testing.T, directory string) {
	t.Helper()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
}

// input is the value of an input id of the oracle: the names it gives its kinds of argument, or
// a code.
func input(id string) locales.Arg {
	named := map[string]string{
		"empty": "", "zero": "0", "upper": "EN", "native": "_native", "unknown": "qwerty", "path": "../data/de",
	}
	switch id {
	case "null":
		return nil
	case "enum-fr":
		return locales.French
	case "data-fr":
		return locales.LocaleData{Code: "fr", Alias: "fr_FR", Native: "Français", Localized: "English"}
	}
	if value, ok := named[id]; ok {
		return value
	}
	return id
}

// replay compares one case of a scenario with what the service answers.
func replay(t *testing.T, c *compare, svc *locales.Service, sc scenario, id string) {
	t.Helper()
	rest := strings.TrimPrefix(id, "locales:"+sc.name+":")
	parts := strings.Split(rest, ":")
	ctx := t.Context()
	switch {
	case len(parts) == 2 && slices.Contains([]string{"available", "installed", "uninstalled", "protects"}, parts[0]):
		aliased := parts[1] == "aliased"
		var got []string
		switch parts[0] {
		case "available":
			got = svc.Available(ctx, aliased)
		case "installed":
			got = svc.Installed(ctx, aliased)
		case "uninstalled":
			got = svc.Uninstalled(ctx, aliased)
		case "protects":
			got = svc.Protects(ctx, aliased)
		}
		c.equal(id, got)
	case len(parts) == 2 && (parts[0] == "current" || parts[0] == "fallback"):
		if parts[0] == "current" {
			c.equal(id, svc.Current(ctx, parts[1] == "aliased"))
		} else {
			c.equal(id, svc.Fallback(ctx, parts[1] == "aliased"))
		}
	case len(parts) == 2 && parts[0] == "data":
		data := svc.Data()
		var got any
		var err error
		switch parts[1] {
		case "available":
			got, err = data.Available(ctx)
		case "current":
			got, err = data.Current(ctx)
		case "fallback":
			got, err = data.Fallback(ctx)
		case "installed":
			got, err = data.Installed(ctx)
		case "protects":
			got, err = data.Protects(ctx)
		case "uninstalled":
			got, err = data.Uninstalled(ctx)
		}
		if err != nil {
			t.Fatalf("case %s: %v", id, err)
		}
		c.equal(id, got)
	case len(parts) == 2 && parts[0] == "info" && parts[1] == "default":
		got, err := svc.Info(ctx, nil)
		c.outcome(id, got, err)
	case len(parts) == 1 && parts[0] == "reload":
		// The `locales.reload` divergence: PHP forgets its translator and gets another one back;
		// the names are in the binary and the port has nothing to reload.
		c.equal(id, map[string]any{"ok": true, "value": true})
	case len(parts) == 2 && parts[0] == "set":
		setOutcome(t, c, svc, sc, id, input(parts[1]))
	case len(parts) == 3 && parts[0] == "set" && parts[1] == "enum":
		locale, ok := locales.LocaleOf(parts[2])
		if !ok {
			t.Fatalf("case %s: no locale %s", id, parts[2])
		}
		setOutcome(t, c, svc, sc, id, locale)
	case len(parts) == 2 && slices.Contains([]string{"isAvailable", "isInstalled", "isProtected", "fromAlias", "toAlias", "info"}, parts[0]):
		replayLookup(t, c, svc, id, parts[0], input(parts[1]))
	case len(parts) == 3 && slices.Contains([]string{"is-available", "is-installed", "is-protected"}, parts[0]):
		locale, ok := locales.LocaleOf(parts[2])
		if !ok {
			t.Fatalf("case %s: no locale %s", id, parts[2])
		}
		var arg locales.Arg = locale
		if parts[1] == "string" {
			arg = parts[2]
		}
		replayLookup(t, c, svc, id, sweepMethods[parts[0]], arg)
	default:
		t.Fatalf("no replay for case %s", id)
	}
}

// replayLookup compares one lookup with an argument.
func replayLookup(t *testing.T, c *compare, svc *locales.Service, id, method string, arg locales.Arg) {
	t.Helper()
	ctx := t.Context()
	switch method {
	case "isAvailable":
		c.equal(id, svc.IsAvailable(ctx, arg))
	case "isInstalled":
		c.equal(id, svc.IsInstalled(ctx, arg))
	case "isProtected":
		c.equal(id, svc.IsProtected(ctx, arg))
	case "fromAlias", "toAlias":
		var got any
		if method == "fromAlias" {
			if code, ok := svc.FromAlias(ctx, arg); ok {
				got = code
			}
		} else if alias, ok := svc.ToAlias(ctx, arg); ok {
			got = alias
		}
		c.equal(id, got)
	case "info":
		got, err := svc.Info(ctx, arg)
		c.outcome(id, got, err)
	default:
		t.Fatalf("no replay for case %s", id)
	}
}

// setOutcome calls Set and compares the application's locale and the change with PHP's locale
// and LocaleUpdated events.
func setOutcome(t *testing.T, c *compare, svc *locales.Service, sc scenario, id string, arg locales.Arg) {
	t.Helper()
	_, change := svc.Set(t.Context(), arg)
	got := map[string]any{"locale": sc.locale, "events": []any{}}
	if change != nil {
		got["locale"] = change.Locale
		got["events"] = []any{map[string]any{"locale": change.Locale, "previousLocale": change.Previous}}
	}
	c.equal(id, got)
}

// replayScenarios compares every case of every scenario, the sweeps over all locales apart from
// the rest, and returns how many it compared.
func replayScenarios(t *testing.T, c *compare, sweeps bool) int {
	t.Helper()
	replayed := 0
	for _, sc := range scenarios {
		svc := build(t, sc)
		prefix := "locales:" + sc.name + ":"
		c.cases.StartingWith(prefix).All(t, func(rest, id string, _ any) {
			sweep := strings.Contains(rest, ":enum:") || strings.Contains(rest, ":string:")
			if sweep != sweeps {
				return
			}
			replay(t, c, svc, sc, id)
			replayed++
		})
	}
	return replayed
}

// locales.jsonl holds the Locales service in thirteen applications. This is every list and every
// lookup of each.
func TestConformanceLocales(t *testing.T) {
	c := newCompare(t)
	if replayed := replayScenarios(t, c, false); replayed != 13*111 {
		t.Errorf("compared %d cases of the locale service, want %d", replayed, 13*111)
	}
}

// The sweeps of isAvailable(), isInstalled(), isProtected() and set() over every locale, by enum
// case and by string, in the two applications that have them.
func TestConformanceLocalesSweeps(t *testing.T) {
	c := newCompare(t)
	if replayed := replayScenarios(t, c, true); replayed != 2*774 {
		t.Errorf("compared %d sweeps of the locale service, want %d", replayed, 2*774)
	}
}

// --- what PHP doesn't check, and what the port adds ---

// The `locales.installed.outside-root` divergence: PHP throws a SourcePathException for an entry
// that leads out of the project and refuses the whole list; the port leaves the entry out, so a
// directory outside any project is read, a link out of the directory is never followed, and a
// directory that can't be read has no entries.
func TestInstalledReadsAnyDirectoryItIsGiven(t *testing.T) {
	base := t.TempDir()
	lang := filepath.Join(base, "elsewhere", "lang")
	mkdir(t, filepath.Join(lang, "vendor", "pkg"))
	mkdir(t, filepath.Join(lang, "ja"))
	write(t, filepath.Join(lang, "vendor", "pkg", "nl.json"), "{}")
	write(t, filepath.Join(lang, "ko.txt"), "")
	app := locales.Application{Locale: "en", FallbackLocale: "en", LangPath: lang}
	svc := locales.New(app, nil)
	ctx := t.Context()
	if got, want := svc.Installed(ctx, false), []string{"en", "ja", "ko", "nl"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q", got, want)
	}
	if !svc.IsInstalled(ctx, "nl") {
		t.Error("nl is installed")
	}

	// A link out of the directory is left out, and so is a file that is such a link.
	outside := filepath.Join(base, "outside")
	mkdir(t, outside)
	write(t, filepath.Join(outside, "sv.json"), "{}")
	if err := os.Symlink(outside, filepath.Join(lang, "vendor", "linked")); err != nil {
		t.Skipf("links aren't available: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "sv.json"), filepath.Join(lang, "da.json")); err != nil {
		t.Fatal(err)
	}
	if got := svc.Installed(ctx, false); !slices.Equal(got, []string{"en", "ja", "ko", "nl"}) {
		t.Errorf("Installed follows a link out of the directory: %q", got)
	}

	// An entry that leads out of the project root is left out where the same entry inside it counts.
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "lang", "vendor", "pkg"))
	write(t, filepath.Join(root, "lang", "fr.json"), "{}")
	write(t, filepath.Join(root, "lang", "vendor", "pkg", "nl.json"), "{}")
	if err := os.Symlink(filepath.Join(base, "elsewhere", "lang", "ja"), filepath.Join(root, "lang", "ja")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(base, filepath.Join(root, "lang", "vendor", "linked")); err != nil {
		t.Fatal(err)
	}
	inside := locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: filepath.Join(root, "lang"), ProjectRoot: root}, nil)
	if got, want := inside.Installed(ctx, false), []string{"en", "fr", "nl"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q", got, want)
	}

	// A directory that can't be read has no entries, as PHP's glob() answers nothing.
	locked := filepath.Join(base, "locked")
	mkdir(t, locked)
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if _, err := os.ReadDir(locked); err == nil {
		t.Skip("this user reads a directory without permission")
	}
	secret := locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: locked}, nil)
	if got, want := secret.Installed(ctx, false), []string{"en"}; !slices.Equal(got, want) {
		t.Errorf("Installed in a directory that can't be read gives %q, want %q", got, want)
	}
}

// The vendor directory that leads out of the boundary is left out as a whole, whatever it leads
// to: a package in it that leads back in counts for nothing.
func TestAVendorDirectoryOutOfTheBoundaryIsLeftOut(t *testing.T) {
	ctx := t.Context()
	base := t.TempDir()
	lang := filepath.Join(base, "project", "lang")
	mkdir(t, filepath.Join(lang, "vendor-pkg"))
	write(t, filepath.Join(lang, "vendor-pkg", "ja.json"), "{}")
	outside := filepath.Join(base, "outside")
	mkdir(t, filepath.Join(outside, "pkg"))
	write(t, filepath.Join(outside, "pkg", "sv.json"), "{}")
	if err := os.Symlink(filepath.Join(lang, "vendor-pkg"), filepath.Join(outside, "back")); err != nil {
		t.Skipf("links aren't available: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(lang, "vendor")); err != nil {
		t.Skipf("links aren't available: %v", err)
	}
	for _, app := range []locales.Application{
		{Locale: "en", FallbackLocale: "en", LangPath: lang},
		{Locale: "en", FallbackLocale: "en", LangPath: lang, ProjectRoot: filepath.Join(base, "project")},
	} {
		if got, want := locales.New(app, nil).Installed(ctx, false), []string{"en"}; !slices.Equal(got, want) {
			t.Errorf("Installed with vendor as a link out gives %q, want %q", got, want)
		}
	}
}

// write puts content into a file.
func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The language directory is held to the project root: one that leads out of it, a link
// included, gives no installed locale, as PHP throws a SourcePathException for it. An empty
// language path reads nothing, and a project root that is the filesystem root holds everything.
func TestTheLanguageDirectoryIsHeldToTheProject(t *testing.T) {
	ctx := t.Context()
	en := func(app locales.Application) *locales.Service {
		return locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: app.LangPath, ProjectRoot: app.ProjectRoot}, nil)
	}
	base := t.TempDir()
	outside := filepath.Join(base, "outside")
	mkdir(t, outside)
	write(t, filepath.Join(outside, "fr.json"), "{}")
	root := filepath.Join(base, "project")
	mkdir(t, root)
	if err := os.Symlink(outside, filepath.Join(root, "lang")); err != nil {
		t.Skipf("links aren't available: %v", err)
	}
	lang := filepath.Join(root, "lang")

	// The language directory is a link out of the project: nothing in it counts, so it can't
	// make a locale installed, and Set changes nothing.
	held := en(locales.Application{LangPath: lang, ProjectRoot: root})
	if got, want := held.Installed(ctx, false), []string{"en"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q: the language directory leads out of the project", got, want)
	}
	if _, change := held.Set(ctx, "fr"); change != nil {
		t.Errorf("Set of fr changed %v through a language directory outside the project", change)
	}
	// The same directory is read when it is the root of its own.
	own := en(locales.Application{LangPath: lang})
	if got, want := own.Installed(ctx, false), []string{"en", "fr"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q from a language directory that is its own root", got, want)
	}

	// An entry that leads out of the project doesn't count, and a sibling whose name has the
	// project's name as its prefix is outside it.
	project := filepath.Join(base, "project-root")
	lang = filepath.Join(project, "lang")
	mkdir(t, lang)
	write(t, filepath.Join(lang, "de.json"), "{}")
	sibling := filepath.Join(base, "project-root-other")
	mkdir(t, sibling)
	write(t, filepath.Join(sibling, "fr.json"), "{}")
	if err := os.Symlink(sibling, filepath.Join(lang, "sv")); err != nil {
		t.Fatal(err)
	}
	if got, want := en(locales.Application{LangPath: lang, ProjectRoot: project}).Installed(ctx, false), []string{"de", "en"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q", got, want)
	}

	// The filesystem root holds everything, a link to another directory included.
	if got, want := en(locales.Application{LangPath: lang, ProjectRoot: string(filepath.Separator)}).Installed(ctx, false), []string{"de", "en", "sv"}; !slices.Equal(got, want) {
		t.Errorf("Installed with the filesystem root as the project gives %q, want %q", got, want)
	}

	// An empty language path reads nothing, not even the working directory.
	work := t.TempDir()
	mkdir(t, filepath.Join(work, "lang"))
	write(t, filepath.Join(work, "fr.json"), "{}")
	t.Chdir(work)
	if got, want := en(locales.Application{}).Installed(ctx, false), []string{"en"}; !slices.Equal(got, want) {
		t.Errorf("Installed with an empty language path gives %q, want %q", got, want)
	}
	if got, want := en(locales.Application{LangPath: "."}).Installed(ctx, false), []string{"en", "fr"}; !slices.Equal(got, want) {
		t.Errorf("Installed with the working directory as the language path gives %q, want %q", got, want)
	}
}

// The answers PHP 8.5.12 gave when it was run against the packages at its pins, for a language
// path that holds `..` or a link. PHP's realpath() applies `..` after the links before it were
// resolved, and refuses a `..` that follows a missing directory, a path that leaves the project
// and a file. The port answers the same where PHP answers, and finds nothing installed where PHP
// refuses. The path gives the same answer relative to the project and absolute.
func TestTheLanguagePathIsResolvedAsPHPResolvesIt(t *testing.T) {
	ctx := t.Context()
	base := t.TempDir()
	project := filepath.Join(base, "project")
	lang := filepath.Join(project, "lang")
	mkdir(t, lang)
	mkdir(t, filepath.Join(project, "actual", "child"))
	for _, file := range []string{"lang/en.json", "lang/fr.json", "lang/sv.json", "actual/de.json", "afile"} {
		write(t, filepath.Join(project, filepath.FromSlash(file)), "{}")
	}
	outside := filepath.Join(base, "outside")
	mkdir(t, outside)
	for _, link := range [][2]string{
		{filepath.Join(project, "in"), filepath.Join(project, "actual", "child")},
		{filepath.Join(project, "out"), outside},
	} {
		if err := os.Symlink(link[1], link[0]); err != nil {
			t.Skipf("links aren't available: %v", err)
		}
	}
	t.Chdir(project)

	answers := map[string][]string{
		"lang":            {"en", "fr", "sv"},
		"lang/../lang":    {"en", "fr", "sv"},
		"in/..":           {"de", "en"}, // the link is resolved before `..` counts
		"actual":          {"de", "en"},
		"missing":         {"en"}, // a missing directory has no entries
		"missing/../lang": {"en"}, // PHP refuses: `..` follows a missing directory
		"out":             {"en"}, // PHP refuses: the link leads out of the project
		"out/..":          {"en"}, // PHP refuses: the link leads out of the project
		"afile":           {"en"}, // PHP refuses: a file
	}
	for path, want := range answers {
		for _, spelled := range []string{path, project + string(filepath.Separator) + path} {
			app := locales.Application{Locale: "en", FallbackLocale: "en", LangPath: spelled, ProjectRoot: project}
			if got := locales.New(app, nil).Installed(ctx, false); !slices.Equal(got, want) {
				t.Errorf("Installed with the language path %q gives %q, want %q", spelled, got, want)
			}
		}
	}
}

// PHP's comparison is no total order: "2" and "10" compare as numbers, "10" and "1a" as text, and
// "1a" and "2" as text. The port's sort only asks the comparison, so it ends, and the list is
// still every locale once. The order is then the port's own, which the README says.
func TestAliasesThatSortInconsistentlyNeverPanic(t *testing.T) {
	aliases := locales.Aliases{
		{Canonical: "fr", Alias: "2"}, {Canonical: "de", Alias: "10"}, {Canonical: "en", Alias: "1a"},
	}
	svc := locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: "/nonexistent"}, aliases)
	ctx := t.Context()
	available := svc.Available(ctx, true)
	// A cycle can't be sorted: sorted as Go sorts, the list is still every locale once, with the
	// three aliases in place of their codes.
	aliased := map[string]string{"fr": "2", "de": "10", "en": "1a"}
	want := make([]string, 0, len(available))
	for _, locale := range locales.Values() {
		if alias, ok := aliased[locale.String()]; ok {
			want = append(want, alias)
			continue
		}
		want = append(want, locale.String())
	}
	got := slices.Clone(available)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("Available isn't every locale once: %q", available)
	}
	if again := svc.Available(ctx, true); !slices.Equal(again, available) {
		t.Errorf("Available of the same aliases gives %q and then %q", available, again)
	}
	// The current and the fallback locale, aliased 1a, is installed because it is protected.
	if got := len(svc.Uninstalled(ctx, true)); got != 128 {
		t.Errorf("Uninstalled lists %d locales, want 128", got)
	}
}

// The pairs are read in order, as a PHP array is: the pair given later wins an alias two codes
// share, and a pair for a code that already has one replaces the alias.
func TestAliasesAreReadInTheirOrder(t *testing.T) {
	svc := locales.Aliases{{Canonical: "fr", Alias: "fr-old"}}
	ctx := t.Context()
	of := func(aliases locales.Aliases) *locales.Service {
		return locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: "/nonexistent"}, aliases)
	}
	if code, ok := of(svc).FromAlias(ctx, "fr-old"); !ok || code != "fr" {
		t.Errorf("fr-old names %q, %v; want fr", code, ok)
	}
	svc = append(svc, locales.Alias{Canonical: "fr", Alias: "fr-new"})
	if code, _ := of(svc).FromAlias(ctx, "fr-old"); code != "fr-old" {
		t.Errorf("the alias a code had before still names %q; want itself, fr-old", code)
	}
	if code, ok := of(svc).FromAlias(ctx, "fr-new"); !ok || code != "fr" {
		t.Errorf("fr-new names %q, %v; want fr", code, ok)
	}
	if alias, ok := of(svc).ToAlias(ctx, "fr"); !ok || alias != "fr-new" {
		t.Errorf("fr is aliased %q, %v; want fr-new", alias, ok)
	}

	shared := locales.Aliases{{Canonical: "de", Alias: "shared"}, {Canonical: "en", Alias: "shared"}}
	if code, _ := of(shared).FromAlias(ctx, "shared"); code != "en" {
		t.Errorf("the alias two codes share names %q; want en, the pair given later", code)
	}
	shared = append(shared, locales.Alias{Canonical: "en", Alias: "english"})
	if code, _ := of(shared).FromAlias(ctx, "shared"); code != "de" {
		t.Errorf("the alias two codes shared names %q after en took another; want de", code)
	}
	if aliases := of(shared).Aliases(); !slices.Equal(aliases, shared) {
		t.Errorf("Aliases gives %v, want the pairs as they were given: %v", aliases, shared)
	}
}

// An alias can be the reserved display locale: PHP then reads the native names through it.
func TestTheNativeDisplayLocaleAsAlias(t *testing.T) {
	names := locales.NewLocaleNames(locales.Aliases{{Canonical: "fr", Alias: "_native"}, {Canonical: "de", Alias: "de-DE"}})
	all, err := names.All("_native", locales.Unsorted)
	if err != nil || len(all) == 0 || all[0].Localized != "Afrikaans" {
		t.Errorf("All of the native display locale gives %v, %v; want the native names", all, err)
	}
	if got, err := names.One("_native", "de"); err != nil || got.Localized != "Deutsch" {
		t.Errorf("One of de in the native display locale gives %v, %v; want Deutsch", got, err)
	}
	if all, err := names.All(nil, locales.Unsorted); err != nil || all[0].Localized != "Afrikaans" {
		t.Errorf("All of nil gives %v, %v; want the native names", all, err)
	}
	// The native display locale as the locale looked up has no row: an error, as in PHP.
	if _, err := names.One("de-DE", "_native"); !errors.Is(err, locales.ErrUnknownLocale) {
		t.Errorf("One of the native display locale as a locale gives %v; want ErrUnknownLocale", err)
	}
	if got, _ := names.One("de-DE", "fr"); got.Alias != "_native" {
		t.Errorf("fr is aliased %q, want _native", got.Alias)
	}
}

// The recheck of the Rust port's release gate found the edges of PHP's numeric comparison:
// integers are compared exactly, -0 and 0.0 are one number, and an overflow is infinite.
func TestNumericAliasesCompareAsPHPDoes(t *testing.T) {
	of := func(aliases locales.Aliases) *locales.Service {
		return locales.New(locales.Application{Locale: "fr", FallbackLocale: "en", LangPath: "/nonexistent"}, aliases)
	}
	ctx := t.Context()

	// Two integers PHP can tell apart stay apart.
	distinct := of(locales.Aliases{{Canonical: "fr", Alias: "9007199254740993"}, {Canonical: "en", Alias: "9007199254740992"}})
	if got := len(distinct.Protects(ctx, true)); got != 2 {
		t.Errorf("Protects lists %d locales, want 2: the two integers differ", got)
	}

	// -0 and 0.0 are one number: PHP keeps the first, the current locale's.
	zeros := of(locales.Aliases{{Canonical: "fr", Alias: "0.0"}, {Canonical: "en", Alias: "-0"}})
	if got := zeros.Protects(ctx, true); !slices.Equal(got, []string{"0.0"}) {
		t.Errorf("Protects gives %q, want the current locale's 0.0 alone", got)
	}

	// An overflow is infinite, so it sorts after every number.
	overflow := of(locales.Aliases{{Canonical: "fr", Alias: "9"}, {Canonical: "en", Alias: "2e999"}})
	available := overflow.Available(ctx, true)
	position := func(code string) int { return slices.Index(available, code) }
	if !(position("9") < position("2e999")) {
		t.Errorf("an infinite alias sorts after 9: %q", available)
	}
}

// --- the port's own contract ---

// A locale set on one context lasts for that context only: another context still reads the
// configured locale, and a context given a locale twice keeps the last.
func TestSetPutsTheLocaleOnItsContext(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "fr.json"), "{}")
	svc := locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: root}, nil)
	base := t.Context()
	first, change := svc.Set(base, "fr")
	if change == nil || change.Locale != "fr" || change.Previous != "en" {
		t.Fatalf("Set of an installed locale changed %v, want fr over en", change)
	}
	if got := svc.Current(first, false); got != "fr" {
		t.Errorf("Current gives %q on the context Set returned, want fr", got)
	}
	if got := svc.Current(base, false); got != "en" {
		t.Errorf("Current gives %q on the context Set was given, want en: a locale isn't set for every request", got)
	}
	second, change := svc.Set(first, "en")
	if change == nil || change.Locale != "en" || change.Previous != "fr" {
		t.Fatalf("Set of the locale that was already set changed %v, want en over fr", change)
	}
	if got := svc.Current(second, false); got != "en" {
		t.Errorf("Current gives %q, want en", got)
	}
	if got := svc.Current(first, false); got != "fr" {
		t.Errorf("Current gives %q on the earlier context, want fr", got)
	}
	// The lists read the locale of the context they are given.
	if got := svc.Protects(first, false); !slices.Equal(got, []string{"fr", "en"}) {
		t.Errorf("Protects gives %q on the context, want fr and en", got)
	}
	if data, err := svc.Data().Current(first); err != nil || data.Code != "fr" || data.Localized != "Français" {
		t.Errorf("Data().Current gives %v, %v; want fr named in French", data, err)
	}
	// A locale that isn't installed changes nothing, and gives the context back as it was.
	if same, change := svc.Set(base, "de"); change != nil || same != base {
		t.Errorf("Set of a locale without translations changed %v", change)
	}
	if same, change := svc.Set(base, nil); change != nil || same != base {
		t.Errorf("Set of nil changed %v", change)
	}
}

// The locale a context carries belongs to the service that set it: each application has a service
// of its own, and one reads its configured locale on a context that another's Set returned.
func TestTheLocaleOfAContextBelongsToItsService(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	lang := filepath.Join(root, "lang")
	mkdir(t, lang)
	write(t, filepath.Join(lang, "en.json"), "{}")
	write(t, filepath.Join(lang, "de.json"), "{}")
	english := locales.New(locales.Application{Locale: "en", LangPath: lang}, nil)
	italian := locales.New(locales.Application{Locale: "it", LangPath: lang}, nil)
	set, change := english.Set(ctx, "de")
	if change == nil {
		t.Fatal("Set of de changed nothing")
	}
	if got, want := english.Current(set, false), "de"; got != want {
		t.Errorf("the service that set the locale reads %q, want %q", got, want)
	}
	if got, want := italian.Current(set, false), "it"; got != want {
		t.Errorf("another service reads %q on that context, want its own %q", got, want)
	}
	if got, want := english.Current(ctx, false), "en"; got != want {
		t.Errorf("the service reads %q on the context Set was given, want %q", got, want)
	}
}

// A value of another type is no locale: it never panics, and a lookup that can fail says so.
func TestALocaleOfAnotherTypeIsNoLocale(t *testing.T) {
	svc := locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: "/nonexistent"}, nil)
	names := locales.NewLocaleNames(nil)
	type named string
	ctx := t.Context()
	// Only a string, a Locale, a LocaleData and a pointer to one are locales: a string of another
	// named type is not, as PHP refuses every type but its four.
	for _, value := range []any{123, true, 1.5, []string{"fr"}, struct{}{}, make(chan int), named("fr"), new(locales.Locale)} {
		if locales.AcceptsInput(value) {
			t.Errorf("AcceptsInput accepts %T", value)
		}
		if code, ok := locales.Normalize(value); ok || code != "" {
			t.Errorf("Normalize of %T gives %q, %v", value, code, ok)
		}
		if svc.IsAvailable(ctx, value) || svc.IsInstalled(ctx, value) || svc.IsProtected(ctx, value) {
			t.Errorf("a %T is a locale for the service", value)
		}
		if code, ok := svc.FromAlias(ctx, value); ok || code != "" {
			t.Errorf("FromAlias of %T gives %q, %v", value, code, ok)
		}
		if alias, ok := svc.ToAlias(ctx, value); ok || alias != "" {
			t.Errorf("ToAlias of %T gives %q, %v", value, alias, ok)
		}
		if _, change := svc.Set(ctx, value); change != nil {
			t.Errorf("Set of %T changed the locale", value)
		}
		_, infoErr := svc.Info(ctx, value)
		_, oneErr := names.One(value, "fr")
		_, oneArgErr := names.One("fr", value)
		_, allErr := names.All(value, locales.Unsorted)
		for _, err := range []error{infoErr, oneErr, oneArgErr, allErr} {
			if !errors.Is(err, locales.ErrInvalidArgument) {
				t.Errorf("a %T gives %v, want an error that matches ErrInvalidArgument", value, err)
			}
		}
	}
	// Every kind PHP accepts is accepted, and a pointer to the data of a locale is the data.
	data := locales.LocaleData{Code: "fr", Alias: "fr_FR", Native: "Français", Localized: "English"}
	for _, value := range []any{nil, "fr", locales.French, data, &data} {
		if !locales.AcceptsInput(value) {
			t.Errorf("AcceptsInput refuses %v (%T)", value, value)
		}
	}
	if code, ok := locales.Normalize(&data); !ok || code != "fr" {
		t.Errorf("Normalize of a pointer to LocaleData gives %q, %v", code, ok)
	}
	if code, ok := svc.FromAlias(ctx, &data); !ok || code != "fr" {
		t.Errorf("FromAlias of a pointer to LocaleData gives %q, %v", code, ok)
	}
	if code, ok := svc.FromAlias(ctx, nil); !ok || code != "en" {
		t.Errorf("FromAlias of nil gives %q, %v; want the current locale", code, ok)
	}
	if got, err := svc.Info(ctx, 123); err == nil || got != (locales.LocaleData{}) {
		t.Error("Info of an int gives a locale")
	}
}

// The answers PHP 8.5.12 gave when it was run against the packages at their pins, for a
// LocaleData whose code is an alias or no locale. PHP takes the code of a LocaleData as it is
// everywhere but in info(), which checks it again as a string.
func TestTheDataOfALocaleIsTakenAsItIs(t *testing.T) {
	root := t.TempDir()
	for _, file := range []string{"de-CH.json", "fr.json", "en.json"} {
		write(t, filepath.Join(root, file), "{}")
	}
	svc := locales.New(locales.Application{Locale: "fr", FallbackLocale: "en", LangPath: root},
		locales.Aliases{{Canonical: "de_CH", Alias: "de-CH"}, {Canonical: "fr", Alias: "fr_FR"}})
	ctx := t.Context()
	data := func(code, alias string) locales.LocaleData {
		return locales.LocaleData{Code: code, Alias: alias, Native: "n", Localized: "l"}
	}

	// info() resolves the code once more: the data of an alias names its locale.
	for _, want := range []struct {
		code, alias string
		data        locales.LocaleData
	}{
		{"de-CH", "x", locales.LocaleData{Code: "de_CH", Alias: "de-CH", Native: "Deutsch (Schweiz)", Localized: "Allemand (Suisse)"}},
		{"fr_FR", "whatever", locales.LocaleData{Code: "fr", Alias: "fr_FR", Native: "Français", Localized: "Français"}},
	} {
		if got, err := svc.Info(ctx, data(want.code, want.alias)); err != nil || got != want.data {
			t.Errorf("Info of the data of %s gives %v, %v; want %v", want.code, got, err, want.data)
		}
	}
	for code, message := range map[string]string{"xx": "Unknown locale: xx", "": "Unknown locale: ", "0": "Unknown locale: 0"} {
		if _, err := svc.Info(ctx, data(code, "x")); err == nil || err.Error() != message {
			t.Errorf("Info of the data of %q gives %v, want %q", code, err, message)
		}
	}

	// Everywhere else the code is taken as it is: an alias is no locale there.
	if svc.IsAvailable(ctx, data("de-CH", "x")) {
		t.Error("the data of an alias is available")
	}
	if svc.IsInstalled(ctx, data("de-CH", "x")) {
		t.Error("the data of an alias is installed")
	}
	if !svc.IsInstalled(ctx, data("de_CH", "x")) {
		t.Error("the data of de_CH isn't installed")
	}
	if svc.IsProtected(ctx, data("fr_FR", "x")) || !svc.IsProtected(ctx, data("fr", "x")) {
		t.Error("the data of fr_FR is protected or the data of fr isn't")
	}
	if code, ok := svc.FromAlias(ctx, data("de-CH", "x")); !ok || code != "de-CH" {
		t.Errorf("FromAlias of the data of an alias gives %q, %v; want the code as it is", code, ok)
	}
	if alias, ok := svc.ToAlias(ctx, data("de_CH", "x")); !ok || alias != "x" {
		t.Errorf("ToAlias of the data gives %q, %v; want the alias as it is", alias, ok)
	}
	if _, change := svc.Set(ctx, data("de-CH", "x")); change != nil {
		t.Errorf("Set of the data of an alias changed %v", change)
	}
	if next, change := svc.Set(ctx, data("de_CH", "x")); change == nil || change.Locale != "de_CH" || svc.Current(next, false) != "de_CH" {
		t.Errorf("Set of the data of de_CH changed %v", change)
	}
	if got, want := svc.Installed(ctx, true), []string{"de-CH", "en", "fr_FR"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q", got, want)
	}
	if got, want := svc.Installed(ctx, false), []string{"de_CH", "en", "fr"}; !slices.Equal(got, want) {
		t.Errorf("Installed by code gives %q, want %q", got, want)
	}
}

// The answers PHP 8.5.12 gave for an alias whose code isn't a locale, and for an alias that is
// another locale's code: the alias map is flipped as it is, and info() names the code it
// resolved to.
func TestAliasesOfOtherCodesAnswerAsPHPDoes(t *testing.T) {
	root := t.TempDir()
	for _, file := range []string{"xx.json", "fr.json", "en.json", "sv.json"} {
		write(t, filepath.Join(root, file), "{}")
	}
	// zzz isn't a locale, and sv's alias is the code of French.
	svc := locales.New(locales.Application{Locale: "fr", FallbackLocale: "en", LangPath: root},
		locales.Aliases{{Canonical: "zzz", Alias: "xx"}, {Canonical: "sv", Alias: "fr"}})
	ctx := t.Context()

	if code, ok := svc.FromAlias(ctx, "xx"); !ok || code != "zzz" {
		t.Errorf("FromAlias of xx gives %q, %v; want zzz", code, ok)
	}
	for code, want := range map[string]string{"zzz": "xx", "xx": "xx"} {
		if alias, ok := svc.ToAlias(ctx, code); !ok || alias != want {
			t.Errorf("ToAlias of %s gives %q, %v; want %s", code, alias, ok, want)
		}
	}
	for code, want := range map[string]bool{"xx": false, "zzz": false, "fr": true, "sv": true} {
		if got := svc.IsAvailable(ctx, code); got != want {
			t.Errorf("IsAvailable of %s gives %v, want %v", code, got, want)
		}
	}
	for _, code := range []string{"xx", "zzz"} {
		if _, err := svc.Info(ctx, code); err == nil || err.Error() != "Unknown locale: zzz" {
			t.Errorf("Info of %s gives %v, want Unknown locale: zzz", code, err)
		}
	}
	// sv is aliased fr, so the current locale fr is sv: it is named in Swedish, under its alias.
	for _, locale := range []locales.Arg{"sv", nil} {
		got, err := svc.Info(ctx, locale)
		if want := (locales.LocaleData{Code: "sv", Alias: "fr", Native: "Svenska", Localized: "Svenska"}); err != nil || got != want {
			t.Errorf("Info of %v gives %v, %v; want %v", locale, got, err, want)
		}
	}
	if got := svc.Current(ctx, true); got != "fr" {
		t.Errorf("Current gives %q, want fr", got)
	}
	if got := svc.Current(ctx, false); got != "sv" {
		t.Errorf("Current by code gives %q, want sv", got)
	}
	for aliased, want := range map[bool][]string{true: {"en", "fr"}, false: {"en", "sv"}} {
		if got := svc.Installed(ctx, aliased); !slices.Equal(got, want) {
			t.Errorf("Installed(%v) gives %q, want %q", aliased, got, want)
		}
	}
	if got := svc.Protects(ctx, true); !slices.Equal(got, []string{"fr", "en"}) {
		t.Errorf("Protects gives %q, want fr and en", got)
	}
	installed, err := svc.Data().Installed(ctx)
	if err != nil || len(installed) != 2 || installed[0].Code != "en" || installed[0].Alias != "en" ||
		installed[1].Code != "sv" || installed[1].Alias != "fr" {
		t.Errorf("Data().Installed gives %v, %v; want en as en and sv as fr", installed, err)
	}
	if all, err := svc.Data().Available(ctx); err != nil || len(all) != 129 {
		t.Errorf("Data().Available gives %d locales, %v; want 129", len(all), err)
	}
}

// The answers PHP 8.5.12 gave when it was run against the packages at their pins, for aliases
// that are numbers. Collection::contains() compares loosely, so isInstalled() and isProtected()
// look the code up loosely, and set() sets what it was given.
func TestMembershipIsLooseAsPHPDoes(t *testing.T) {
	ctx := t.Context()
	data := func(code string) locales.LocaleData {
		return locales.LocaleData{Code: code, Alias: "x", Native: "n", Localized: "l"}
	}
	chained := func(locale string) *locales.Service {
		root := t.TempDir()
		write(t, filepath.Join(root, "fr.json"), "{}")
		aliases := locales.Aliases{{Canonical: "01", Alias: "fr"}, {Canonical: "de", Alias: "01"}}
		return locales.New(locales.Application{Locale: locale, FallbackLocale: "en", LangPath: root}, aliases)
	}

	// The installed list by code holds "01", which is no locale: an alias of an alias.
	svc := chained("en")
	for aliased, want := range map[bool][]string{false: {"01", "en"}, true: {"en"}} {
		if got := svc.Installed(ctx, aliased); !slices.Equal(got, want) {
			t.Errorf("Installed(%v) gives %q, want %q", aliased, got, want)
		}
	}
	if svc.IsAvailable(ctx, "1") {
		t.Error("1 is available")
	}
	for code, want := range map[string]bool{
		"1": true, "01": false, "1.0": true, "1 ": true, "fr": true, "de": false, "en": true,
	} {
		if got := svc.IsInstalled(ctx, code); got != want {
			t.Errorf("IsInstalled of %q gives %v, want %v", code, got, want)
		}
	}
	for _, code := range []string{"1", "01"} {
		if !svc.IsInstalled(ctx, data(code)) {
			t.Errorf("IsInstalled of the data of %q gives false, want true", code)
		}
	}
	for _, code := range []string{"1", "1.0", "0"} {
		if svc.IsProtected(ctx, code) {
			t.Errorf("%s is protected", code)
		}
	}
	for code, want := range map[string]string{"1": "1", "01": "de", "fr": "01", "de": "de"} {
		if got, ok := svc.FromAlias(ctx, code); !ok || got != want {
			t.Errorf("FromAlias of %q gives %q, %v; want %q", code, got, ok, want)
		}
	}
	for code, want := range map[string]string{"1": "1", "01": "fr", "de": "01"} {
		if got, ok := svc.ToAlias(ctx, code); !ok || got != want {
			t.Errorf("ToAlias of %q gives %q, %v; want %q", code, got, ok, want)
		}
	}
	if _, err := svc.Info(ctx, "1"); err == nil || err.Error() != "Unknown locale: 1" {
		t.Errorf("Info of 1 gives %v", err)
	}
	german := locales.LocaleData{Code: "de", Alias: "01", Native: "Deutsch", Localized: "German"}
	for _, code := range []string{"01", "de"} {
		if got, err := svc.Info(ctx, code); err != nil || got != german {
			t.Errorf("Info of %q gives %v, %v; want %v", code, got, err, german)
		}
	}
	for _, want := range []locales.LocaleChange{{Locale: "1", Previous: "en"}, {Locale: "1.0", Previous: "en"}} {
		if _, change := svc.Set(ctx, want.Locale); change == nil || *change != want {
			t.Errorf("Set of %q changed %v, want %v", want.Locale, change, want)
		}
	}
	if _, change := svc.Set(ctx, data("1")); change == nil || change.Locale != "1" {
		t.Errorf("Set of the data of 1 changed %v", change)
	}
	if _, change := svc.Set(ctx, "de"); change != nil {
		t.Errorf("Set of de changed %v", change)
	}
	if got, want := svc.Protects(ctx, false), []string{"en"}; !slices.Equal(got, want) {
		t.Errorf("Protects gives %q, want %q", got, want)
	}
	installed, err := svc.Data().Installed(ctx)
	if err != nil || len(installed) != 2 || installed[0].Code != "de" || installed[0].Alias != "01" ||
		installed[1].Code != "en" || installed[1].Alias != "en" {
		t.Errorf("Data().Installed gives %v, %v; want de as 01 and en as en", installed, err)
	}
	if _, err := svc.Data().Uninstalled(ctx); err == nil {
		t.Error("Data().Uninstalled succeeds where PHP fails: 01 has no row")
	}

	// The application's locale is fr, which the aliases hide: the fallback is the current locale.
	svc = chained("fr")
	for _, aliased := range []bool{false, true} {
		if got := svc.Current(ctx, aliased); got != "en" {
			t.Errorf("Current(%v) gives %q, want en", aliased, got)
		}
		if got, want := svc.Protects(ctx, aliased), []string{"en"}; !slices.Equal(got, want) {
			t.Errorf("Protects(%v) gives %q, want %q", aliased, got, want)
		}
	}
	if svc.IsProtected(ctx, "1") || svc.IsProtected(ctx, data("1")) {
		t.Error("1 is protected")
	}
	if _, change := svc.Set(ctx, "1"); change == nil || change.Locale != "1" {
		t.Errorf("Set of 1 changed %v", change)
	}
	if _, change := svc.Set(ctx, "de"); change != nil {
		t.Errorf("Set of de changed %v", change)
	}

	// Numbers as aliases: the list by code is ordinary, and only what it holds is installed.
	root := t.TempDir()
	for _, file := range []string{"fr.json", "1", "01"} {
		write(t, filepath.Join(root, file), "{}")
	}
	svc = locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: root},
		locales.Aliases{{Canonical: "fr", Alias: "1"}, {Canonical: "de", Alias: "01"}})
	for aliased, want := range map[bool][]string{false: {"de", "en", "fr"}, true: {"01", "en"}} {
		if got := svc.Installed(ctx, aliased); !slices.Equal(got, want) {
			t.Errorf("Installed(%v) gives %q, want %q", aliased, got, want)
		}
	}
	for code, want := range map[string]bool{"1": true, "01": true, "1.0": false, " 1": false, "1e0": false, "de": true, "fr": true} {
		if got := svc.IsInstalled(ctx, code); got != want {
			t.Errorf("IsInstalled of %q gives %v, want %v", code, got, want)
		}
	}
	for _, code := range []string{"1", "01", "1.0"} {
		if svc.IsProtected(ctx, code) {
			t.Errorf("%s is protected", code)
		}
	}
	if next, change := svc.Set(ctx, "01"); change == nil || change.Locale != "de" || svc.Current(next, false) != "de" {
		t.Errorf("Set of 01 changed %v", change)
	}
	if _, change := svc.Set(ctx, "1.0"); change != nil {
		t.Errorf("Set of 1.0 changed %v", change)
	}
	if _, change := svc.Set(ctx, data("1.0")); change != nil {
		t.Errorf("Set of the data of 1.0 changed %v", change)
	}
	if slices.Contains(svc.Uninstalled(ctx, false), "de") {
		t.Error("de isn't installed")
	}
}

// The port's own answer for a canonical code that is written like an integer, which the README
// lists as a difference. PHP turns the key "1" into an integer, so an alias configured for it
// makes fromAlias("fr"), isAvailable("fr"), installed(), isInstalled("fr"), info("fr") and
// set("fr") fail with a TypeError: PHP 8.5.12 answered exactly that when it was run against the
// packages at their pins. The port stores its keys as strings and keeps the code as it is, as it
// does for any code that isn't one of the 129. Where another alias makes that code the name of a
// locale, the port answers for that locale, and PHP fails on the same calls.
func TestACodeWrittenLikeAnIntegerStaysAString(t *testing.T) {
	ctx := t.Context()
	svc := func(entries ...string) *locales.Service {
		root := t.TempDir()
		for _, entry := range entries {
			write(t, filepath.Join(root, entry), "{}")
		}
		return locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: root},
			locales.Aliases{{Canonical: "1", Alias: "fr"}})
	}
	none := svc()
	for code, want := range map[string]string{"1": "fr", "fr": "fr"} {
		if got, ok := none.ToAlias(ctx, code); !ok || got != want {
			t.Errorf("ToAlias of %q gives %q, %v; want %q", code, got, ok, want)
		}
	}
	if got, ok := none.FromAlias(ctx, "fr"); !ok || got != "1" {
		t.Errorf("FromAlias of fr gives %q, %v; want the code 1", got, ok)
	}
	if none.IsAvailable(ctx, "fr") {
		t.Error("fr is available behind the alias of 1")
	}
	if got := none.Current(ctx, true); got != "en" {
		t.Errorf("Current gives %q, want en", got)
	}
	if got := len(none.Available(ctx, true)); got != 129 {
		t.Errorf("Available by alias lists %d locales, want 129", got)
	}
	if got, want := none.Installed(ctx, false), []string{"en"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q", got, want)
	}
	// An entry named 1 is installed by its alias in PHP, which then fails; here it is no locale.
	withFile := svc("1.json")
	for _, aliased := range []bool{false, true} {
		if got, want := withFile.Installed(ctx, aliased), []string{"en"}; !slices.Equal(got, want) {
			t.Errorf("Installed(%v) gives %q, want %q", aliased, got, want)
		}
	}
	if _, change := withFile.Set(ctx, "1"); change != nil {
		t.Errorf("Set of 1 changed %v", change)
	}

	// An alias of an alias: 1 names de, so fr.json is installed as 1 and is named as German.
	root := t.TempDir()
	write(t, filepath.Join(root, "fr.json"), "{}")
	chained := locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: root},
		locales.Aliases{{Canonical: "1", Alias: "fr"}, {Canonical: "de", Alias: "1"}})
	for aliased, want := range map[bool][]string{false: {"1", "en"}, true: {"en"}} {
		if got := chained.Installed(ctx, aliased); !slices.Equal(got, want) {
			t.Errorf("Installed(%v) gives %q with 1 as the alias of de, want %q", aliased, got, want)
		}
	}
	for code, want := range map[string]bool{"fr": true, "1": false, "de": false} {
		if got := chained.IsInstalled(ctx, code); got != want {
			t.Errorf("IsInstalled of %q gives %v with 1 as the alias of de, want %v", code, got, want)
		}
	}
	german := locales.LocaleData{Code: "de", Alias: "1", Native: "Deutsch", Localized: "German"}
	for _, code := range []string{"fr", "1"} {
		if got, err := chained.Info(ctx, code); err != nil || got != german {
			t.Errorf("Info of %q gives %v, %v with 1 as the alias of de; want %v", code, got, err, german)
		}
	}
	next, change := chained.Set(ctx, "fr")
	if change == nil || change.Locale != "1" || chained.Current(next, false) != "de" {
		t.Errorf("Set of fr changed %v with 1 as the alias of de, want the locale 1", change)
	}
}

// The answers PHP 8.5.12 gave when it was run against the packages at its pins, for entries of
// the language directory that only look like a locale, and for a current locale and a fallback
// locale that come from the configured fallback and from its alias.
func TestWhatTheLanguageDirectoryCounts(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	lang := filepath.Join(root, "lang")
	// The name without its last extension must be the locale, and only *.json counts below vendor.
	// An entry whose name starts with a dot counts nowhere, even where an alias is such a name.
	for _, entry := range []string{"sv.json.bak", "vendor/acme/sv.php", "vendor/acme/de.json.bak", ".de.json", ".fr.json", "fr.json.bak", "en"} {
		if entry == "en" {
			mkdir(t, filepath.Join(lang, entry))
			continue
		}
		mkdir(t, filepath.Join(lang, filepath.Dir(filepath.FromSlash(entry))))
		write(t, filepath.Join(lang, filepath.FromSlash(entry)), "{}")
	}
	aliases := locales.Aliases{{Canonical: "en", Alias: "en-US"}, {Canonical: "de", Alias: "de-CH"}, {Canonical: "fr", Alias: ".fr"}}
	svc := locales.New(locales.Application{Locale: "zz", FallbackLocale: "xx", LangPath: lang}, aliases)
	for aliased, want := range map[bool][]string{false: {"en"}, true: {"en-US"}} {
		if got := svc.Installed(ctx, aliased); !slices.Equal(got, want) {
			t.Errorf("Installed(%v) gives %q, want %q", aliased, got, want)
		}
	}
	for code, want := range map[string]bool{"sv": false, "de": false, "en-US": true, "fr": false, ".fr": false} {
		if got := svc.IsInstalled(ctx, code); got != want {
			t.Errorf("IsInstalled of %s gives %v, want %v", code, got, want)
		}
	}
	// Neither the locale nor the fallback is a locale: the fallback is en, under its alias.
	for _, aliased := range []bool{false, true} {
		want := "en"
		if aliased {
			want = "en-US"
		}
		if got := svc.Current(ctx, aliased); got != want {
			t.Errorf("Current(%v) gives %q, want %q", aliased, got, want)
		}
		if got := svc.Fallback(ctx, aliased); got != want {
			t.Errorf("Fallback(%v) gives %q, want %q", aliased, got, want)
		}
	}

	// The locale isn't a locale and the fallback is: the fallback is the current locale, by its
	// alias when aliases are asked for.
	svc = locales.New(locales.Application{Locale: "zz", FallbackLocale: "de", LangPath: lang}, aliases)
	for aliased, want := range map[bool]string{false: "de", true: "de-CH"} {
		if got := svc.Current(ctx, aliased); got != want {
			t.Errorf("Current(%v) gives %q, want %q", aliased, got, want)
		}
		if got := svc.Fallback(ctx, aliased); got != want {
			t.Errorf("Fallback(%v) gives %q, want %q", aliased, got, want)
		}
		if got := svc.Protects(ctx, aliased); !slices.Equal(got, []string{want}) {
			t.Errorf("Protects(%v) gives %q, want %q", aliased, got, want)
		}
	}
	if got, err := svc.Info(ctx, nil); err != nil || got.Code != "de" {
		t.Errorf("Info of the current locale gives %v, %v; want de", got, err)
	}
}

// LocaleOf finds the locale of a code, and ParseLocale gives that locale and not another.
func TestParseLocaleGivesTheCodeItsLocale(t *testing.T) {
	for code, want := range map[string]locales.Locale{"pt_BR": locales.PortugueseBrazil, "sv": locales.Swedish, "de_CH": locales.GermanSwitzerland} {
		if got, err := locales.ParseLocale(code); err != nil || got != want || got.String() != code {
			t.Errorf("ParseLocale(%q) gives %v, %v; want %v", code, got, err, want)
		}
		if got, ok := locales.LocaleOf(code); !ok || got != want {
			t.Errorf("LocaleOf(%q) gives %v, %v; want %v", code, got, ok, want)
		}
	}
}

// sweepMethods names the sweep ids of the oracle after the lookups they call.
var sweepMethods = map[string]string{
	"is-available": "isAvailable", "is-installed": "isInstalled", "is-protected": "isProtected",
}
