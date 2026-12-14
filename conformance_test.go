package locales_test

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/bowerbird-si/laravel-go-locales"
	"github.com/bowerbird-si/laravel-go-locales/attributes"
	"github.com/bowerbird-si/laravel-go-locales/httpstatuses"
	"github.com/bowerbird-si/laravel-go-locales/internal/fixtures"
)

// The shared PHP fixtures live in testdata/conformance, copied from their owner by
// `scripts/kit parity sync`. PHP is the oracle: every case here compares the port's answer with
// what the pinned PHP packages produced, and a failure names the case.
const fixturesDir = "testdata/conformance"

// compare is one test's record of the fixture cases it has compared, so that each test can say
// it compared a whole group and none is left out. Every comparison is counted for the whole
// package: a case that is compared again fails the test that does it, and TestMain fails a full
// run when a case was compared by no test.
type compare struct {
	t     *testing.T
	cases fixtures.Set
	ids   map[string]bool
}

func newCompare(t *testing.T) *compare {
	t.Helper()
	return &compare{t: t, cases: fixtures.Load(t, fixturesDir), ids: map[string]bool{}}
}

// claim records that this test compared a case.
func (c *compare) claim(id string) {
	c.t.Helper()
	c.ids[id] = true
	claims.Lock()
	defer claims.Unlock()
	seen := claims.byCase[id]
	if seen.times > 0 {
		if seen.test != c.t.Name() {
			c.t.Errorf("case %s is compared by %s and by %s", id, seen.test, c.t.Name())
		} else {
			c.t.Errorf("case %s is compared twice by %s", id, c.t.Name())
		}
	}
	claims.byCase[id] = comparison{test: c.t.Name(), times: seen.times + 1}
}

// get is the value of a case.
func (c *compare) get(id string) any {
	c.t.Helper()
	c.claim(id)
	return c.cases.Get(c.t, id)
}

// equal fails the test when the port's answer differs from the case's value.
func (c *compare) equal(id string, got any) {
	c.t.Helper()
	fixtures.Equal(c.t, got, c.get(id), id)
}

// outcome compares a locale with its names, or the error that replaced it, with the case's
// outcome: a plain value is a success, and an object with "ok": false is a failure.
func (c *compare) outcome(id string, got locales.LocaleData, err error) {
	c.t.Helper()
	fixtures.Outcome(c.t, got, err, c.get(id), id)
}

// want fails the test unless exactly n cases were compared.
func (c *compare) want(n int) {
	c.t.Helper()
	if len(c.ids) != n {
		c.t.Errorf("compared %d fixture cases, want %d", len(c.ids), n)
	}
}

// comparison is one comparison of a fixture case: the test that made it and how many were made.
type comparison struct {
	test  string
	times int
}

// claims is every comparison of a fixture case the tests of this package have made.
var claims = struct {
	sync.Mutex
	byCase map[string]comparison
}{byCase: map[string]comparison{}}

// TestMain runs the tests. A full run is then held to the package's word: the tests compare
// every fixture case, and each exactly once. A run that selects its tests, with -run or -skip,
// is left to the tests that ran.
func TestMain(m *testing.M) {
	code := m.Run()
	if !fullRun() {
		os.Exit(code)
	}
	set, err := fixtures.All(fixturesDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "the fixtures:", err)
		os.Exit(1)
	}
	claims.Lock()
	defer claims.Unlock()
	missing, extra := 0, 0
	for id := range set {
		if _, ok := claims.byCase[id]; !ok {
			missing++
			if missing <= 5 {
				fmt.Fprintf(os.Stderr, "no test compares the case %s\n", id)
			}
		}
	}
	for id := range claims.byCase {
		if _, ok := set[id]; !ok {
			extra++
			if extra <= 5 {
				fmt.Fprintf(os.Stderr, "a test compares %s, which isn't a case of the fixtures\n", id)
			}
		}
	}
	switch {
	case missing > 0:
		fmt.Fprintf(os.Stderr, "%d of %d fixture cases are compared by no test\n", missing, len(set))
		code = 1
	case extra > 0:
		fmt.Fprintf(os.Stderr, "%d compared cases aren't in the fixtures\n", extra)
		code = 1
	case len(set) != 4582:
		fmt.Fprintf(os.Stderr, "the fixtures hold %d cases, want 4,582\n", len(set))
		code = 1
	}
	os.Exit(code)
}

// fullRun says whether every test runs: no pattern selects them with -run or leaves them out
// with -skip.
func fullRun() bool {
	for _, name := range []string{"test.run", "test.skip"} {
		if selected := flag.Lookup(name); selected != nil && selected.Value.String() != "" {
			return false
		}
	}
	return true
}

// The fixtures are the format this runner reads, and there are as many as the owner counts.
func TestConformanceManifest(t *testing.T) {
	set := fixtures.Load(t, fixturesDir)
	raw, err := os.ReadFile(filepath.Join(fixturesDir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := fixtures.Object(fixtures.Decode(t, raw, "manifest.json"))
	if manifest["format_version"] != float64(1) {
		t.Fatalf("the fixtures are format version %v; this runner reads version 1", manifest["format_version"])
	}
	if float64(len(set)) != manifest["cases"] {
		t.Errorf("the fixtures hold %d cases by id; manifest.json says %v", len(set), manifest["cases"])
	}
	if manifest["cases"] != float64(4582) {
		t.Errorf("manifest.json counts %v cases; want 4,582", manifest["cases"])
	}
}

// --- native-locale-names 2.10.0 ---

// sortOrder is one of the three orders of the native names, by the name of its case.
type sortOrder struct {
	name string
	by   locales.SortBy
}

var sorts = []sortOrder{{"none", locales.SortByNone}, {"key", locales.SortByKey}, {"value", locales.SortByValue}}

// native.jsonl holds LocaleNames::get() for every display locale, in each of the three orders.
func TestConformanceNativeNames(t *testing.T) {
	c := newCompare(t)
	checked := 0
	byName := func(rest string) (locales.SortBy, bool) {
		parts := strings.Split(rest, ":")
		// The sweep is `<file>:<sort>`; the edge cases of native.json have longer ids.
		if len(parts) != 2 {
			return 0, false
		}
		i := slices.IndexFunc(sorts, func(s sortOrder) bool { return s.name == parts[1] })
		if i < 0 {
			return 0, false
		}
		return sorts[i].by, true
	}
	c.cases.StartingWith("native:").All(t, func(rest, id string, value any) {
		by, ok := byName(rest)
		if !ok {
			return
		}
		fixtures.Equal(t, pairs(locales.NativeNames(strings.SplitN(rest, ":", 2)[0], by)), value, id)
		c.claim(id)
		checked++
	})
	if checked != 130*3 {
		t.Errorf("compared %d sweeps of the native names, want %d", checked, 130*3)
	}
}

// native.json: the same with an empty, an unknown, an upper-case and a path-like locale, and a
// changed default.
func TestConformanceNativeEdges(t *testing.T) {
	c := newCompare(t)
	inputs := []struct{ id, display string }{
		{"null", ""},
		{"empty", ""},
		{"zero", "0"},
		{"en", "en"},
		{"upper", "EN"},
		{"native", locales.NativeDisplay},
		{"unknown", "qwerty"},
	}
	expected := map[string]any{}
	for _, input := range inputs {
		for _, sort := range sorts {
			id := "native:get:" + input.id + ":" + sort.name
			expected[id] = c.get(id)
			fixtures.Equal(t, pairs(locales.NativeNames(input.display, sort.by)), expected[id], id)
		}
	}
	c.equal("native:get:enum:key", pairs(locales.NativeNames(locales.French.String(), locales.SortByKey)))

	// PHP reads another file through a path in the locale; the port has no file, so a path-like
	// locale gives the native names. That is the `native.path` divergence.
	if !fixtures.Bool(c.get("native:get:path-is-english")) {
		t.Error("PHP reads the English names through ../data/en; the case says it doesn't")
	}
	path := locales.NativeNames("../data/en", locales.SortByNone)
	fixtures.Equal(t, pairs(path), expected["native:get:null:none"], "native:get:path: a path-like locale gives the native names")
	c.claim("native:get:path")
	if slices.Equal(path, locales.NativeNames("en", locales.SortByNone)) {
		t.Error("a path-like locale gives the English names, as it does in PHP and must not here")
	}

	// The default file, which PHP changes through LocaleNames::$default.
	c.equal("native:default-changed:null", pairs(locales.NativeNamesWithDefault("fr", "", locales.SortByNone)))
	c.equal("native:default-changed:null-key", pairs(locales.NativeNamesWithDefault("fr", "", locales.SortByKey)))
	if !fixtures.Bool(c.get("native:default-changed:unknown-is-french")) {
		t.Error("PHP gives the French names for an unknown locale once its default is French")
	}
	if got, want := locales.NativeNamesWithDefault("fr", "qwerty", locales.SortByNone), locales.NativeNames("fr", locales.SortByNone); !slices.Equal(got, want) {
		t.Errorf("an unknown locale gives the changed default: got %v", got)
	}
	if got, want := locales.NativeNamesWithDefault("fr", "en", locales.SortByNone), locales.NativeNames("fr", locales.SortByNone); slices.Equal(got, want) {
		t.Error("a known locale gives its own names, not the default's")
	}
	if got := locales.NativeNamesWithDefault("nowhere", "", locales.SortByNone); got != nil {
		t.Errorf("a default without names gives an empty list, got %v", got)
	}

	if got := len(locales.NativeNames("", locales.SortByNone)); got != 129 {
		t.Errorf("the native names list %d locales, want 129", got)
	}
	c.claim("native:get:count")
	if !fixtures.Bool(c.get("native:get:default-is-not-english")) {
		t.Error("PHP's default list is not the English one")
	}
	c.want(29)
}

// The diverged rows `native.path`, `native.arr` and `native.filesystem`: what PHP does, and what
// the port does instead.
func TestFileHelpersDifferFromPHP(t *testing.T) {
	c := newCompare(t)
	// PHP resolves a locale to one of its files, and reads and writes those files.
	for _, code := range []string{"en", "_native", "unknown", "", "0", "../data/en"} {
		id := "native:path-exists:" + code
		answer := c.get(id).([]any)
		if answer[0] != answer[1] {
			t.Errorf("case %s: PHP answered %v against its own expectation", id, answer)
		}
		// The port has names where PHP has a file, except for the path, which reaches no locale.
		hasNames := locales.NativeNamesWithDefault("nowhere", code, locales.SortByNone) != nil
		if code != "../data/en" && hasNames != fixtures.Bool(answer[1]) {
			t.Errorf("case %s: PHP's Path::exists says %v, the port %v has names", id, answer[1], hasNames)
		}
	}
	for _, id := range []string{"native:path-resolve-real", "native:path-resolve-plain"} {
		if !fixtures.Bool(c.get(id)) {
			t.Errorf("case %s: PHP resolves the path", id)
		}
	}
	if fixtures.Bool(c.get("native:path-resolve-unknown")) {
		t.Error("case native:path-resolve-unknown: PHP resolves the path of an unknown locale")
	}
	c.equal("native:filesystem-load-missing", []any{})
	c.equal("native:filesystem-load-directory", []any{})
	c.equal("native:filesystem-load-native", 129)

	// The port has the same names without a file: a display locale that is no file of PHP's, as
	// unknown and ../data/en are, gives the native names, and a known one gives its own.
	native := locales.NativeNames("", locales.SortByNone)
	for _, display := range []string{"unknown", "../data/en"} {
		if got := locales.NativeNames(display, locales.SortByNone); !slices.Equal(got, native) {
			t.Errorf("%s gives its own names, want the native names", display)
		}
	}
	if got := locales.NativeNames("en", locales.SortByNone); slices.Equal(got, native) {
		t.Error("en gives the native names")
	}

	// PHP's Arr sorts any array with SORT_REGULAR: "2" and "10" compare as numbers, and "x" as a
	// string. The port sorts its lists with the same comparison.
	want := map[string]string{
		"native:arr-sort-by-none":  `[["b","2"],["a","10"],["c","x"]]`,
		"native:arr-sort-by-key":   `[["a","10"],["b","2"],["c","x"]]`,
		"native:arr-sort-by-value": `[["b","2"],["a","10"],["c","x"]]`,
		"native:arr-sort":          `[["b","2"],["a","10"],["c","x"]]`,
		"native:arr-ksort":         `[["a","10"],["b","2"],["c","x"]]`,
	}
	for id, want := range want {
		if got := fixtures.Show(c.get(id)); got != want {
			t.Errorf("case %s: PHP gives %s, want %s", id, got, want)
		}
	}
	svc := locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: "/nonexistent"},
		locales.Aliases{{Canonical: "fr", Alias: "10"}, {Canonical: "de", Alias: "9"}, {Canonical: "en", Alias: "x"}})
	available := svc.Available(t.Context(), true)
	position := func(code string) int { return slices.Index(available, code) }
	if !(position("9") < position("10") && position("10") < position("x")) {
		t.Errorf("numeric aliases compare as numbers: %v", available)
	}
	c.want(17)
}

// --- locale-list 20.2.0 ---

func TestConformanceLocaleEnum(t *testing.T) {
	c := newCompare(t)
	values := locales.Values()
	if len(values) != 129 {
		t.Fatalf("the Locale enum has %d cases, want 129", len(values))
	}
	declared := make([][2]string, len(values))
	for i, locale := range values {
		declared[i] = [2]string{locale.Name(), locale.String()}
	}
	c.equal("list:locale-cases", declared)
	for _, id := range []string{"list:locale-values", "list:locale-collection-values", "list:locale-collection-default"} {
		c.equal(id, values)
	}
	c.equal("list:locale-collection-cases", codes(values))

	directions := locales.Directions()
	declaredDirections := make([][2]string, len(directions))
	for i, direction := range directions {
		declaredDirections[i] = [2]string{direction.Name(), direction.String()}
	}
	c.equal("list:direction-cases", declaredDirections)
	if d, ok := locales.DirectionOf("rtl"); !ok || d != locales.DirectionRightToLeft {
		t.Errorf(`DirectionOf("rtl") = %v, %v`, d, ok)
	}
	if _, ok := locales.DirectionOf("LTR"); ok {
		t.Error(`DirectionOf("LTR") finds a direction`)
	}
	// The cases of SortBy by their value, which come from the port's constants.
	sortBy := []any{[]any{"None", int(locales.SortByNone)}, []any{"Key", int(locales.SortByKey)}, []any{"Value", int(locales.SortByValue)}}
	c.equal("list:sort-by-cases", sortBy)

	for _, code := range []string{"qwerty", "", "FR", "fr_FR", "0", "_native"} {
		var got any
		if locale, ok := locales.LocaleOf(code); ok {
			got = locale.Name()
		}
		c.equal("list:try-from:"+code, got)
	}
	for _, locale := range values {
		code := locale.String()
		if found, ok := locales.LocaleOf(code); !ok || found != locale {
			t.Errorf("case list:from:%s: LocaleOf gives %v, %v", code, found, ok)
		}
		c.equal("list:from:"+code, locale.Name())
	}
	locale, err := locales.ParseLocale("qwerty")
	if !errors.Is(err, locales.ErrUnknownLocale) || locale != "" {
		t.Errorf(`ParseLocale("qwerty") = %v, %v; want an error that matches ErrUnknownLocale`, locale, err)
	}
	var unknown *locales.UnknownLocaleError
	if !errors.As(err, &unknown) || unknown.Locale != "qwerty" || err.Error() != "Unknown locale: qwerty" {
		t.Errorf("the error of an unknown locale is %#v, %v", unknown, err)
	}
	if ok, has := c.get("list:from:unknown").(map[string]any)["ok"]; !has || ok != false {
		t.Error("case list:from:unknown: PHP's Locale::from() doesn't throw")
	}
	// The release gate of the Rust port broke each of these without a test noticing.
	if got, err := locales.ParseLocale("fr"); err != nil || got != locales.French {
		t.Errorf(`ParseLocale("fr") = %v, %v`, got, err)
	}
	if locales.SortByNone != 0 || locales.Unsorted != 0 {
		t.Error("the zero values of the sort enums aren't the unsorted ones")
	}
	c.want(143)
}

// codes lists the codes of locales, in their order.
func codes(locales []locales.Locale) []string {
	out := make([]string, len(locales))
	for i, locale := range locales {
		out[i] = locale.String()
	}
	return out
}

// pairs is a list of names as the fixtures hold one: a pair of code and name for each locale.
func pairs(names []locales.LocaleName) [][]string {
	out := make([][]string, len(names))
	for i, name := range names {
		out[i] = []string{name.Code, name.Name}
	}
	return out
}

// --- locale-names 20.2.0 ---

// names.jsonl holds LocaleNames::all() for every display locale: the list, its keys, and both
// sorted orders.
func TestConformanceNamesAll(t *testing.T) {
	c := newCompare(t)
	names := locales.NewLocaleNames(nil)
	checked := 0
	c.cases.StartingWith("names:").All(t, func(rest, id string, value any) {
		parts := strings.Split(rest, ":")
		var file, order string
		switch {
		case len(parts) == 2 && parts[0] == "all":
			file, order = parts[1], "list"
		case len(parts) == 2 && parts[0] == "all-keyed":
			file, order = parts[1], "keyed"
		case len(parts) == 3 && parts[0] == "sorted":
			file, order = parts[1], parts[2]
		default:
			return
		}
		by := locales.Unsorted
		if order == "ascending" {
			by = locales.Ascending
		}
		if order == "descending" {
			by = locales.Descending
		}
		all, err := names.All(file, by)
		if err != nil {
			t.Fatalf("case %s: %v", id, err)
		}
		if order == "list" {
			// The list with all four names of each locale; the other orders are recorded as keys.
			fixtures.Equal(t, all, value, id)
		} else {
			keys := make([]string, len(all))
			for i, data := range all {
				keys[i] = data.Code
			}
			fixtures.Equal(t, keys, value, id)
		}
		c.claim(id)
		checked++
	})
	if checked != 130*4 {
		t.Errorf("compared %d lists of names, want %d", checked, 130*4)
	}
}

// names.json and names_aliases.json: one() by code, alias and enum, with and without aliases,
// and their errors.
func TestConformanceNamesOne(t *testing.T) {
	c := newCompare(t)
	named := func(id string) locales.Arg {
		switch id {
		case "null":
			return nil
		case "enum-German":
			return locales.German
		case "enum-French":
			return locales.French
		}
		return id
	}
	names := locales.NewLocaleNames(nil)
	for _, display := range []string{"en", "_native", "de", "fr"} {
		for _, target := range []string{"en", "_native", "fr", "de_CH", "qwerty", "../data/de", ""} {
			id := "names:one:" + display + ":" + target
			got, err := names.One(display, target)
			c.outcome(id, got, err)
		}
	}
	c.lookup("names:one:enum:enum", names, locales.German, locales.French)
	c.lookup("names:one:null:enum", names, nil, locales.French)
	// A display locale that is no locale makes All fail as it makes One fail.
	for _, display := range []string{"", "qwerty", "../data/de", "0"} {
		all, err := names.All(display, locales.Unsorted)
		var first locales.LocaleData
		if len(all) > 0 {
			first = all[0]
		}
		c.outcome("names:all-unknown:"+display, first, err)
	}

	// PHP's one('', '') fails as one('_native', '_native') does: on the display locale.
	c.lookup("names:one:empty-equals-native", names, "", "")
	if _, err := names.One(locales.NativeDisplay, locales.NativeDisplay); !errors.Is(err, locales.ErrUnknownLocale) {
		t.Errorf("one('_native', '_native') gives %v, want ErrUnknownLocale as PHP's missing row", err)
	}
	// The same lookups with aliases: PHP's localization_main.aliases.
	configured := locales.NewLocaleNames(locales.Aliases{
		{Canonical: "de", Alias: "de_DE"}, {Canonical: "fr", Alias: "fr_FR"}, {Canonical: "pt_BR", Alias: "pt-br"},
	})
	for _, pair := range [][2]string{
		{"de", "fr"}, {"de_DE", "fr_FR"}, {"enum-German", "enum-French"}, {"_native", "fr_FR"},
		{"null", "fr_FR"}, {"de", "pt-br"}, {"de", "pt_BR"}, {"fr_FR", "de_DE"},
	} {
		c.lookup("names:one-aliases:"+pair[0]+":"+pair[1], configured, named(pair[0]), named(pair[1]))
	}
	all, err := configured.All("de_DE", locales.Unsorted)
	if err != nil {
		t.Fatal(err)
	}
	c.equal("names:all-aliases:de_DE:fr", all[slices.IndexFunc(all, func(d locales.LocaleData) bool { return d.Code == "fr" })])
	keys := make([]string, len(all))
	for i, data := range all {
		keys[i] = data.Code
	}
	c.equal("names:all-aliases:de_DE:keys", keys)
	c.equal("names:all-aliases:de_DE:count", len(all))
	c.equal("names:all-aliases:de_DE:fr_FR", slices.Contains(keys, "fr_FR"))
	c.want(47)
}

// lookup compares one lookup of a display locale with a PHP outcome.
func (c *compare) lookup(id string, names *locales.LocaleNames, display, locale locales.Arg) {
	c.t.Helper()
	got, err := names.One(display, locale)
	c.outcome(id, got, err)
}

// --- the service's argument ---

// normalize.json holds Locales::acceptsInput() and Locales::normalize() on every kind of value.
func TestConformanceNormalize(t *testing.T) {
	c := newCompare(t)
	values := map[string]locales.Arg{
		"normalize:null:0": nil,
		"normalize:LaravelLang\\LocaleList\\Locale:1":      locales.French,
		"normalize:LaravelLang\\LocaleNames\\LocaleData:2": locales.LocaleData{Code: "fr", Alias: "fr_FR", Native: "Français", Localized: "English"},
		"normalize:string:3":                               "de",
		"normalize:string:4":                               "0",
		"normalize:string:5":                               "",
		"normalize:array:6":                                []string{"fr"},
		"normalize:int:7":                                  123,
		"normalize:bool:8":                                 true,
		"normalize:float:9":                                1.5,
	}
	for id, value := range values {
		var normalized any
		if code, ok := locales.Normalize(value); ok {
			normalized = code
		}
		c.equal(id, []any{locales.AcceptsInput(value), normalized})
	}
	c.want(10)
}

// --- http-statuses 20.3.1 (via library 20.3.1) ---

func TestConformanceHTTPStatuses(t *testing.T) {
	c := newCompare(t)

	c.equal("http-statuses:locales", httpstatuses.Locales())
	c.equal("http-statuses:keys", httpstatuses.Keys())
	c.equal("http-statuses:message-keys", httpstatuses.MessageKeys())

	for _, locale := range httpstatuses.Locales() {
		codes := httpstatuses.All(locale)
		codePairs := make([][2]string, len(codes))
		for i, entry := range codes {
			codePairs[i] = [2]string{entry.Key, entry.Value}
		}
		c.equal("http-statuses:codes:"+locale, codePairs)

		msgs := httpstatuses.Messages(locale)
		msgPairs := make([][2]string, len(msgs))
		for i, entry := range msgs {
			msgPairs[i] = [2]string{entry.Key, entry.Value}
		}
		c.equal("http-statuses:messages:"+locale, msgPairs)
	}

	// Single-key and numeric-code lookups, including unknownError/0/520.
	codeLookups := []struct {
		id     string
		locale string
		code   int
	}{
		{"http-statuses:lookup:en:200", "en", 200},
		{"http-statuses:lookup:fr:404", "fr", 404},
		{"http-statuses:lookup:fr:0", "fr", 0},
		{"http-statuses:lookup:fr:520", "fr", 520},
		{"http-statuses:lookup:de:418", "de", 418},
		{"http-statuses:lookup:ja:503", "ja", 503},
		{"http-statuses:lookup:ar:403", "ar", 403},
	}
	for _, tc := range codeLookups {
		got, ok := httpstatuses.Code(tc.locale, tc.code)
		if !ok {
			t.Errorf("%s: Code(%q, %d) returned ok=false", tc.id, tc.locale, tc.code)
		}
		c.equal(tc.id, got)
	}
	gotUnknown, ok := httpstatuses.Get("fr", httpstatuses.UnknownErrorKey)
	if !ok {
		t.Error("http-statuses:lookup:fr:unknownError returned ok=false")
	}
	c.equal("http-statuses:lookup:fr:unknownError", gotUnknown)
	if fallback := httpstatuses.CodeOrUnknown("fr", 999); fallback != gotUnknown {
		t.Errorf("CodeOrUnknown(fr, 999) = %q, want %q", fallback, gotUnknown)
	}

	// English phrase (http-statuses.json) lookups.
	for _, tc := range []struct {
		id     string
		locale string
		phrase string
	}{
		{"http-statuses:message:en:Unknown Error", "en", "Unknown Error"},
		{"http-statuses:message:fr:Not Found", "fr", "Not Found"},
		{"http-statuses:message:de:I'm a teapot", "de", "I'm a teapot"},
	} {
		got, ok := httpstatuses.Message(tc.locale, tc.phrase)
		if !ok {
			t.Errorf("%s: Message(%q, %q) returned ok=false", tc.id, tc.locale, tc.phrase)
		}
		c.equal(tc.id, got)
	}

	// Fallbacks to en for unknown, empty, null, "0" and path-like locales in an en/en app.
	for _, tc := range []struct {
		id     string
		locale string
	}{
		{"http-statuses:translator:unknown:404", "qwerty"},
		{"http-statuses:translator:empty:404", ""},
		{"http-statuses:translator:null:404", ""},
		{"http-statuses:translator:zero:404", "0"},
		{"http-statuses:translator:path:404", "../en"},
	} {
		got, ok := httpstatuses.Code(tc.locale, 404)
		if !ok {
			t.Errorf("%s: Code(%q, 404) returned ok=false", tc.id, tc.locale)
		}
		c.equal(tc.id, got)
	}
	gotFallbackMsg, ok := httpstatuses.Message("qwerty", "Not Found")
	if !ok {
		t.Error("http-statuses:translator:unknown:message:Not Found returned ok=false")
	}
	c.equal("http-statuses:translator:unknown:message:Not Found", gotFallbackMsg)

	// Missing keys: PHP's Translator::get() echoes the raw translation key; Go returns ("", false).
	for _, tc := range []struct {
		id     string
		want   string
		lookup func() (string, bool)
	}{
		{"http-statuses:translator:missing:en:999", "http-statuses.999", func() (string, bool) { return httpstatuses.Code("en", 999) }},
		{"http-statuses:translator:missing:fr:not-a-code", "http-statuses.not-a-code", func() (string, bool) { return httpstatuses.Get("fr", "not-a-code") }},
		{"http-statuses:translator:missing:fr:message:Not A Real Status", "Not A Real Status", func() (string, bool) { return httpstatuses.Message("fr", "Not A Real Status") }},
	} {
		if php := c.get(tc.id); php != tc.want {
			t.Errorf("%s: PHP fixture gave %v, want %q", tc.id, php, tc.want)
		}
		if got, ok := tc.lookup(); ok || got != "" {
			t.Errorf("%s: Go lookup gave (%q, %t), want (\"\", false)", tc.id, got, ok)
		}
	}

	// Non-en app (locale=fr, fallback_locale=de): PHP's Translator uses current locale for
	// null/""/"0" and fallback_locale for unknown locales (while JSON returns the key phrase).
	// Standalone httpstatuses always falls back to "en".
	for _, tc := range []struct {
		id      string
		phpWant string
		locale  string
	}{
		{"http-statuses:translator-fr-de:null:404", "Non trouvé", ""},
		{"http-statuses:translator-fr-de:empty:404", "Non trouvé", ""},
		{"http-statuses:translator-fr-de:zero:404", "Non trouvé", "0"},
		{"http-statuses:translator-fr-de:unknown:404", "Nicht gefunden", "qwerty"},
	} {
		if php := c.get(tc.id); php != tc.phpWant {
			t.Errorf("%s: PHP fixture gave %v, want %q", tc.id, php, tc.phpWant)
		}
		if got, ok := httpstatuses.Code(tc.locale, 404); !ok || got != "Not Found" {
			t.Errorf("%s: standalone Code(%q, 404) = (%q, %t), want (\"Not Found\", true)", tc.id, tc.locale, got, ok)
		}
	}
	if php := c.get("http-statuses:translator-fr-de:unknown:message:Not Found"); php != "Not Found" {
		t.Errorf("http-statuses:translator-fr-de:unknown:message:Not Found: PHP fixture gave %v", php)
	}
	if got, ok := httpstatuses.Message("qwerty", "Not Found"); !ok || got != "Not Found" {
		t.Errorf("standalone Message(qwerty, Not Found) = (%q, %t), want (\"Not Found\", true)", got, ok)
	}

	c.want(2*129 + 28)
}

// --- attributes 20.3.1 (via library 20.3.1) ---

func TestConformanceAttributes(t *testing.T) {
	c := newCompare(t)

	c.equal("attributes:locales", attributes.Locales())
	c.equal("attributes:keys", attributes.Keys())

	for _, locale := range attributes.Locales() {
		entries := attributes.All(locale)
		pairs := make([][2]string, len(entries))
		for i, entry := range entries {
			pairs[i] = [2]string{entry.Key, entry.Value}
		}
		c.equal("attributes:all:"+locale, pairs)
	}

	for _, tc := range []struct {
		id     string
		locale string
		key    string
	}{
		{"attributes:lookup:en:affiliate_url", "en", "affiliate_url"},
		{"attributes:lookup:fr:first_name", "fr", "first_name"},
		{"attributes:lookup:fr:password_confirmation", "fr", "password_confirmation"},
		{"attributes:lookup:fr:email", "fr", "email"},
		{"attributes:lookup:de:date_of_birth", "de", "date_of_birth"},
		{"attributes:lookup:es:postal_code", "es", "postal_code"},
		{"attributes:lookup:ja:address", "ja", "address"},
		{"attributes:translator:unknown:first_name", "qwerty", "first_name"},
		{"attributes:translator:empty:email", "", "email"},
		{"attributes:translator:null:password", "", "password"},
		{"attributes:translator:zero:email", "0", "email"},
		{"attributes:translator:path:email", "../en", "email"},
	} {
		got, ok := attributes.Get(tc.locale, tc.key)
		if !ok {
			t.Errorf("%s: Get(%q, %q) returned ok=false", tc.id, tc.locale, tc.key)
		}
		c.equal(tc.id, got)
	}

	// Missing keys: PHP's Translator::get() echoes 'validation.attributes.<key>'; Go returns ("", false).
	for _, tc := range []struct {
		id     string
		locale string
		key    string
	}{
		{"attributes:translator:missing:en:nonexistent_field", "en", "nonexistent_field"},
		{"attributes:translator:missing:fr:nonexistent_field", "fr", "nonexistent_field"},
	} {
		wantPHP := "validation.attributes." + tc.key
		if php := c.get(tc.id); php != wantPHP {
			t.Errorf("%s: PHP fixture gave %v, want %q", tc.id, php, wantPHP)
		}
		if got, ok := attributes.Get(tc.locale, tc.key); ok || got != "" {
			t.Errorf("%s: Get(%q, %q) = (%q, %t), want (\"\", false)", tc.id, tc.locale, tc.key, got, ok)
		}
	}

	// Non-en app (locale=fr, fallback_locale=de): standalone attributes always falls back to "en".
	for _, tc := range []struct {
		id      string
		phpWant string
		locale  string
		key     string
		goWant  string
	}{
		{"attributes:translator-fr-de:null:first_name", "prénom", "", "first_name", "first name"},
		{"attributes:translator-fr-de:empty:email", "e-mail", "", "email", "email"},
		{"attributes:translator-fr-de:zero:email", "e-mail", "0", "email", "email"},
		{"attributes:translator-fr-de:unknown:first_name", "Vorname", "qwerty", "first_name", "first name"},
	} {
		if php := c.get(tc.id); php != tc.phpWant {
			t.Errorf("%s: PHP fixture gave %v, want %q", tc.id, php, tc.phpWant)
		}
		if got, ok := attributes.Get(tc.locale, tc.key); !ok || got != tc.goWant {
			t.Errorf("%s: standalone Get(%q, %q) = (%q, %t), want (%q, true)", tc.id, tc.locale, tc.key, got, ok, tc.goWant)
		}
	}

	c.want(129 + 20)
}
