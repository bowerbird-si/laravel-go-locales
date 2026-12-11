package laravellocales_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-locales"
	"github.com/bowerbird-si/laravel-go-locales/internal/fixtures"
	"github.com/bowerbird-si/laravel-go-locales/laravellocales"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
)

// The adapter against the same fixtures as the root package: through the provider, the helpers
// and the event, in a Laravel for Go application. The fixtures live in the module's testdata.
//
// The root package owns the counted replay of the fixtures: its tests compare each of the 4,147
// cases exactly once, and hold each case to one test. This package replays two scenarios again
// as an integration check of the adapter, and claims no case: a failure still names it.
const fixturesDir = "../testdata/conformance"

// cases is the test's copy of the fixtures.
type cases struct {
	t     *testing.T
	cases fixtures.Set
}

func newCases(t *testing.T) *cases {
	t.Helper()
	return &cases{t: t, cases: fixtures.Load(t, fixturesDir)}
}

// equal fails the test when the adapter's answer differs from the case's value.
func (c *cases) equal(id string, got any) {
	c.t.Helper()
	fixtures.Equal(c.t, got, c.cases.Get(c.t, id), id)
}

// outcome compares a locale with its names, or its error, with the case's outcome.
func (c *cases) outcome(id string, got locales.LocaleData, err error) {
	c.t.Helper()
	fixtures.Outcome(c.t, got, err, c.cases.Get(c.t, id), id)
}

// scenario is an application of the oracle: its locale, its fallback locale, its aliases and the
// entries of its language directory.
type scenario struct {
	name     string
	locale   string
	fallback string
	aliases  locales.Aliases
	entries  []string
}

var scenarios = []scenario{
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
}

// project builds the scenario's project in a directory of its own and returns an application
// with the package installed in it.
func project(t *testing.T, sc scenario, with ...laraveltest.Option) (*laraveltest.Client, string) {
	t.Helper()
	root := t.TempDir()
	lang := filepath.Join(root, "lang")
	makeEntries(t, lang, sc.entries)
	aliases := sc.aliases
	options := laravel.Options{
		Packages: []laravel.Package{
			laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) { cfg.Aliases = aliases }),
		},
	}
	env := laraveltest.Env(map[string]string{
		"APP_BASE_PATH": root, "APP_LOCALE": sc.locale, "APP_FALLBACK_LOCALE": sc.fallback,
	})
	return laraveltest.New(t, options, append([]laraveltest.Option{env}, with...)...), root
}

// makeEntries makes the entries of a language directory: `dir:<name>` a directory and `file:<name>`
// an empty JSON file, the folders above included.
func makeEntries(t *testing.T, lang string, entries []string) {
	t.Helper()
	mkdir(t, lang)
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

// optional is PHP's `string|null`: the value, or nil for false.
func optional(value string, ok bool) any {
	if ok {
		return value
	}
	return nil
}

// replay compares one case of a scenario with what the helpers answer for one context.
func replay(t *testing.T, c *cases, sc scenario, ctx context.Context, dispatched *eventtest.Fake, id string) {
	t.Helper()
	rest := strings.TrimPrefix(id, "locales:"+sc.name+":")
	parts := strings.Split(rest, ":")
	seen := len(dispatched.Dispatched[laravellocales.LocaleUpdated]())
	switch {
	case len(parts) == 2 && slices.Contains([]string{"available", "installed", "uninstalled", "protects"}, parts[0]):
		aliased := parts[1] == "aliased"
		var got []string
		switch parts[0] {
		case "available":
			got = laravellocales.Available(ctx, aliased)
		case "installed":
			got = laravellocales.Installed(ctx, aliased)
		case "uninstalled":
			got = laravellocales.Uninstalled(ctx, aliased)
		case "protects":
			got = laravellocales.Protects(ctx, aliased)
		}
		c.equal(id, got)
	case len(parts) == 2 && parts[0] == "current":
		c.equal(id, laravellocales.Current(ctx, parts[1] == "aliased"))
	case len(parts) == 2 && parts[0] == "fallback":
		c.equal(id, laravellocales.Fallback(ctx, parts[1] == "aliased"))
	case len(parts) == 2 && parts[0] == "data":
		data := laravellocales.Data(ctx)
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
		got, err := laravellocales.Info(ctx, nil)
		c.outcome(id, got, err)
	case len(parts) == 1 && parts[0] == "reload":
		// The `locales.reload` divergence: PHP forgets its translator and gets another one back;
		// the names are in the binary and the port has nothing to reload.
		c.equal(id, map[string]any{"ok": true, "value": true})
	case len(parts) == 2 && parts[0] == "set":
		setOutcome(t, c, sc, ctx, seen, dispatched, id, input(parts[1]))
	case len(parts) == 3 && parts[0] == "set" && parts[1] == "enum":
		locale, ok := locales.LocaleOf(parts[2])
		if !ok {
			t.Fatalf("case %s: no locale %s", id, parts[2])
		}
		setOutcome(t, c, sc, ctx, seen, dispatched, id, locale)
	case len(parts) == 2 && slices.Contains([]string{"isAvailable", "isInstalled", "isProtected", "fromAlias", "toAlias", "info"}, parts[0]):
		replayLookup(t, c, ctx, id, parts[0], input(parts[1]))
	case len(parts) == 3 && slices.Contains([]string{"is-available", "is-installed", "is-protected"}, parts[0]):
		locale, ok := locales.LocaleOf(parts[2])
		if !ok {
			t.Fatalf("case %s: no locale %s", id, parts[2])
		}
		var arg locales.Arg = locale
		if parts[1] == "string" {
			arg = parts[2]
		}
		replayLookup(t, c, ctx, id, sweepMethods[parts[0]], arg)
	default:
		t.Fatalf("no replay for case %s", id)
	}
}

// replayLookup compares one lookup with an argument.
func replayLookup(t *testing.T, c *cases, ctx context.Context, id, method string, arg locales.Arg) {
	t.Helper()
	switch method {
	case "isAvailable":
		c.equal(id, laravellocales.IsAvailable(ctx, arg))
	case "isInstalled":
		c.equal(id, laravellocales.IsInstalled(ctx, arg))
	case "isProtected":
		c.equal(id, laravellocales.IsProtected(ctx, arg))
	case "fromAlias":
		c.equal(id, optional(laravellocales.FromAlias(ctx, arg)))
	case "toAlias":
		c.equal(id, optional(laravellocales.ToAlias(ctx, arg)))
	case "info":
		got, err := laravellocales.Info(ctx, arg)
		c.outcome(id, got, err)
	default:
		t.Fatalf("no replay for case %s", id)
	}
}

// setOutcome calls Set, then compares the application's locale and the LocaleUpdated events
// with PHP's locale and events.
func setOutcome(t *testing.T, c *cases, sc scenario, ctx context.Context, seen int, dispatched *eventtest.Fake, id string, arg locales.Arg) {
	t.Helper()
	next, switched, err := laravellocales.Set(ctx, arg)
	if err != nil {
		t.Fatalf("case %s: %v", id, err)
	}
	locale := sc.locale
	if switched {
		locale = laravellocales.Current(next, false)
	}
	events := []any{}
	for _, event := range dispatched.Dispatched[laravellocales.LocaleUpdated]()[seen:] {
		events = append(events, map[string]any{"locale": event.Locale, "previousLocale": event.PreviousLocale})
	}
	c.equal(id, map[string]any{"locale": locale, "events": events})
}

// sweepMethods names the sweep ids of the oracle after the lookups they call.
var sweepMethods = map[string]string{
	"is-available": "isAvailable", "is-installed": "isInstalled", "is-protected": "isProtected",
}

// The PHP fixtures of two scenarios, through the provider, the helpers and the event: every
// list, every lookup and every call of set().
func TestConformanceHelpers(t *testing.T) {
	for _, sc := range scenarios {
		client, _ := project(t, sc)
		dispatched := eventtest.New(client)
		c := newCases(t)
		replayed := 0
		c.cases.StartingWith("locales:"+sc.name+":").All(t, func(_, id string, _ any) {
			// Each case gets a context of its own, as each of PHP's calls ran on the application
			// with the scenario's locale put back.
			replay(t, c, sc, client.Context(), dispatched, id)
			replayed++
		})
		if replayed != 111 {
			t.Errorf("%s: replayed %d fixture cases, want %d", sc.name, replayed, 111)
		}
	}
}
