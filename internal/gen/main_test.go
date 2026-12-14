package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// gitIn runs Git in dir and returns what it printed; the test fails when Git does.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false", "-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit writes files into a new Git repository in a fresh directory and commits them.
func commit(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	write(t, dir, files)
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "release")
	return dir
}

// write puts content into dir under each name.
func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const (
	nativeLicenceText = "MIT License\n\nCopyright (c) the fixture\n"
	listLicenceText   = "# The MIT License\n\nCopyright (c) the fixture\n"
)

// nativeFixture is a native-locale-names of three data files, whose order is not alphabetical:
// gen has to keep each file's own order and to sort the files by name.
var nativeFixture = map[string]string{
	"LICENSE":           nativeLicenceText,
	"data/_native.json": "{\n    \"fr\": \"Français\",\n    \"en\": \"English\"\n}\n",
	"data/en.json":      "{\n    \"fr\": \"French\",\n    \"en\": \"English\"\n}\n",
	"data/zz.json":      "{\n    \"fr\": \"Français\",\n    \"en\": \"Anglais\"\n}\n",
}

// listFixture is a locale-list whose enum declares the same two locales.
var listFixture = map[string]string{
	"LICENSE.md":     listLicenceText,
	"src/Locale.php": "<?php\n\nenum Locale: string\n{\n    case English = 'en';\n    case French = 'fr';\n}\n",
}

// packages commits both fixtures, makes gen expect the commits they are at for the rest of the
// test, and returns their directories.
func packages(t *testing.T) (native, list string) {
	t.Helper()
	native, list = commit(t, nativeFixture), commit(t, listFixture)
	expectCommits(t, native, list)
	return native, list
}

// expectCommits makes gen expect the commits the two checkouts are at, for the rest of the test.
func expectCommits(t *testing.T, native, list string) {
	t.Helper()
	nativeBefore, listBefore := nativePin, listPin
	t.Cleanup(func() { nativePin, listPin = nativeBefore, listBefore })
	nativePin.commit = gitIn(t, native, "rev-parse", "HEAD")
	listPin.commit = gitIn(t, list, "rev-parse", "HEAD")
}

// generateAt runs gen on both checkouts, by path.
func generateAt(t *testing.T, native, list string) map[string][]byte {
	t.Helper()
	outputs, _, err := generateNames(native, list)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	got := map[string][]byte{}
	for _, out := range outputs {
		got[out.path] = out.data
	}
	return got
}

// gunzip decompresses what gzipBytes wrote.
func gunzip(t *testing.T, raw []byte) []byte {
	t.Helper()
	reader, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	text, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

// changed is files with each change applied; an empty content removes the file.
func changed(files map[string]string, changes map[string]string) map[string]string {
	copy := map[string]string{}
	for name, content := range files {
		copy[name] = content
	}
	for name, content := range changes {
		if content == "" {
			delete(copy, name)
			continue
		}
		copy[name] = content
	}
	return copy
}

// The bundle keeps each file's own order and sorts the files by name; the provenance records
// what it holds; the table names a constant after each of PHP's cases.
func TestGenerateBuildsTheBundleAndTheTable(t *testing.T) {
	native, list := packages(t)
	got := generateAt(t, native, list)
	if len(got) != 3 {
		t.Fatalf("generate wrote %d files, want the bundle, the provenance and the table", len(got))
	}

	text := gunzip(t, got[bundlePath])
	want := `{"_native":[["fr","Français"],["en","English"]],"en":[["fr","French"],["en","English"]],"zz":[["fr","Français"],["en","Anglais"]]}`
	if string(text) != want {
		t.Errorf("the bundle holds %s, want %s", text, want)
	}

	var doc provenance
	if err := json.Unmarshal(got[provenancePath], &doc); err != nil {
		t.Fatalf("PROVENANCE.json: %v", err)
	}
	if doc.Source.Package != nativePin.pkg || doc.Source.Version != nativePin.version || doc.Source.Commit != nativePin.commit {
		t.Errorf("the source is %s %s at %s, want the pin", doc.Source.Package, doc.Source.Version, doc.Source.Commit)
	}
	if doc.Enum.Package != listPin.pkg || doc.Enum.Commit != listPin.commit || doc.Enum.SHA256 != sha256Hex([]byte(listFixture["src/Locale.php"])) {
		t.Errorf("the enum is %s at %s with hash %s, want the pin and the source's hash", doc.Enum.Package, doc.Enum.Commit, doc.Enum.SHA256)
	}
	if doc.Bundle.Path != bundlePath || doc.Bundle.Rows != 6 || doc.Bundle.DisplayLocales != 3 ||
		doc.Bundle.Bytes != len(text) || doc.Bundle.TextSHA256 != sha256Hex(text) || doc.Bundle.SHA256 != sha256Hex(got[bundlePath]) {
		t.Errorf("the bundle's record is %+v, want its path, 3 files, 6 rows, and the size and hashes of what was written", doc.Bundle)
	}
	if len(doc.Source.Files) != 3 || doc.Source.Files["_native.json"] != sha256Hex([]byte(nativeFixture["data/_native.json"])) {
		t.Errorf("the source records the files %v, want the hash of each of the three", doc.Source.Files)
	}

	// gofmt aligns the table's columns, so the order of the cases is checked with whitespace left free.
	table := string(got[tablePath])
	for _, want := range []*regexp.Regexp{
		regexp.MustCompile(`const \(\s*English\s+Locale = "en"\s+French\s+Locale = "fr"\s*\)`),
		regexp.MustCompile(`localeValues = \[\.\.\.\]Locale\{\s*English,\s*French,\s*\}`),
		regexp.MustCompile(`localeNames = map\[Locale\]string\{\s*English:\s+"English",\s*French:\s+"French",\s*\}`),
	} {
		if !want.MatchString(table) {
			t.Errorf("locale_gen.go lacks %s:\n%s", want, table)
		}
	}
}

// gen reads the commit's objects: a working tree changed after the commit takes no part.
func TestGenerateReadsTheCommitNotTheWorkingTree(t *testing.T) {
	native, list := packages(t)
	before := generateAt(t, native, list)
	write(t, native, map[string]string{
		"data/_native.json": "{\"fr\": \"changed\"}",
		"data/extra.json":   "{\"fr\": \"changed\"}",
	})
	write(t, list, map[string]string{"src/Locale.php": "enum Locale: string { case German = 'de'; }"})
	if after := generateAt(t, native, list); !bytes.Equal(before[bundlePath], after[bundlePath]) || !bytes.Equal(before[tablePath], after[tablePath]) {
		t.Errorf("a change to a working tree changed the bundle or the table")
	}
}

// Git's variables in the environment name no other repository: with GIT_DIR pointing at a second
// checkout, gen still reads the directory it was given.
func TestGenerateIgnoresTheGitEnvironment(t *testing.T) {
	native, list := packages(t)
	before := generateAt(t, native, list)
	other := commit(t, map[string]string{"README.md": "another repository\n"})
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_WORK_TREE", other)
	if after := generateAt(t, native, list); !bytes.Equal(before[bundlePath], after[bundlePath]) {
		t.Errorf("GIT_DIR set to another repository changed the bundle")
	}
}

// Anything but the pinned packages at their pinned commits stops gen before it writes.
func TestGenerateStopsAtWhatItCannotTrust(t *testing.T) {
	tests := []struct {
		name   string
		native map[string]string
		list   map[string]string
		want   string
	}{
		{"a package that isn't under the MIT licence",
			changed(nativeFixture, map[string]string{"LICENSE": "Proprietary. All rights reserved."}), listFixture, "MIT"},
		{"a package without a licence file",
			changed(nativeFixture, map[string]string{"LICENSE": ""}), listFixture, "LICENSE"},
		{"a data file that isn't JSON",
			changed(nativeFixture, map[string]string{"data/notes.txt": "notes"}), listFixture, "not a JSON file"},
		{"a data file that isn't an object",
			changed(nativeFixture, map[string]string{"data/en.json": "[\"fr\", \"en\"]"}), listFixture, "not a JSON object"},
		{"a name that isn't a string",
			changed(nativeFixture, map[string]string{"data/en.json": "{\"fr\": 1, \"en\": \"English\"}"}), listFixture, "isn't a string"},
		{"a data file with other codes",
			changed(nativeFixture, map[string]string{"data/en.json": "{\"en\": \"English\", \"de\": \"German\"}"}), listFixture, "same codes"},
		{"a data file with a code twice",
			changed(nativeFixture, map[string]string{"data/en.json": "{\"fr\": \"French\", \"fr\": \"Français\", \"en\": \"English\"}"}), listFixture, "same codes"},
		{"no native file",
			changed(nativeFixture, map[string]string{"data/_native.json": ""}), listFixture, "_native.json"},
		{"an enum case the names lack",
			nativeFixture, changed(listFixture, map[string]string{"src/Locale.php": "enum Locale: string { case English = 'en'; case German = 'de'; }"}), "different locales"},
		{"an enum case named like a keyword",
			nativeFixture, changed(listFixture, map[string]string{"src/Locale.php": "enum Locale: string { case English = 'en'; case func = 'fr'; }"}), "Go identifier"},
		{"an enum case named twice",
			nativeFixture, changed(listFixture, map[string]string{"src/Locale.php": "enum Locale: string { case Same = 'en'; case Same = 'fr'; }"}), "twice"},
		{"an enum with no case",
			nativeFixture, changed(listFixture, map[string]string{"src/Locale.php": "enum Locale: string {}\n"}), "no case"},
		{"a package without the enum's source",
			nativeFixture, changed(listFixture, map[string]string{"src/Locale.php": ""}), "git show"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			native, list := commit(t, test.native), commit(t, test.list)
			expectCommits(t, native, list)
			if _, _, err := generateNames(native, list); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("generate gave %v, want an error that says %q", err, test.want)
			}
		})
	}
}

// A checkout at another commit, and a directory that isn't a checkout, are refused by name.
func TestGenerateRefusesAnotherCommitAndNoCheckout(t *testing.T) {
	native, list := packages(t)
	gitIn(t, native, "commit", "-q", "--allow-empty", "-m", "later")
	if _, _, err := generateNames(native, list); err == nil || !strings.Contains(err.Error(), "pinned "+nativePin.pkg+" "+nativePin.version) {
		t.Errorf("a checkout at another commit gave %v, want the pinned release named", err)
	}
	plain := t.TempDir()
	write(t, plain, nativeFixture)
	if _, _, err := generateNames(plain, list); err == nil || !strings.Contains(err.Error(), "not a Git checkout") {
		t.Errorf("a directory with the release's files and no Git gave %v, want it refused", err)
	}
}

// -check fails for a file that differs and for one that's missing, and passes for what gen wrote.
func TestCheckOutputs(t *testing.T) {
	native, list := packages(t)
	outputs, _, err := generateNames(native, list)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := checkOutputs(root, outputs); err == nil || !strings.Contains(err.Error(), "no such file") {
		t.Errorf("checkOutputs on an empty root gave %v, want every file reported missing", err)
	}
	if err := writeOutputs(root, outputs); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputs(root, outputs); err != nil {
		t.Errorf("checkOutputs on what gen wrote gave %v, want nothing", err)
	}
	for _, out := range outputs {
		info, err := os.Stat(filepath.Join(root, out.path))
		if err != nil || info.Mode().Perm() != 0o644 {
			t.Errorf("%s has mode %v, %v; want 0644 whatever the umask", out.path, info, err)
		}
	}
	path := filepath.Join(root, bundlePath)
	if err := os.WriteFile(path, append([]byte("x"), outputs[0].data...), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputs(root, outputs); err == nil || !strings.Contains(err.Error(), bundlePath+" differs") {
		t.Errorf("checkOutputs on a changed bundle gave %v, want it named", err)
	}
}

func TestTranslationParsers(t *testing.T) {
	php := `<?php return ['404' => 'Not Found', '418' => 'I\'m a teapot', '0' => 'Not Found'];`
	jsonSource := `{"I'm a teapot":"I'm a teapot","Not Found":"Not Found"}`
	keys, messages, err := parseStatuses([]byte(php), []byte(jsonSource))
	if err != nil {
		t.Fatal(err)
	}
	if want := [][2]string{{"404", "Not Found"}, {"418", "I'm a teapot"}, {"0", "Not Found"}}; !slices.Equal(keys, want) {
		t.Errorf("status keys = %v, want %v", keys, want)
	}
	if want := []string{"I'm a teapot", "Not Found"}; !slices.Equal(messages, want) {
		t.Errorf("message keys = %v, want %v", messages, want)
	}
	for _, invalid := range []string{
		`{"Not Found":"missing","I'm a teapot":"I'm a teapot"}`,
		`{"Not Found":"Not Found"}`,
		`{"Not Found":"Not Found","I'm a teapot":"I'm a teapot","Extra":"Extra"}`,
		`{"Not Found":"Not Found","I'm a teapot":"I'm a teapot","Not Found":"Not Found"}`,
		jsonSource + "}",
	} {
		if _, _, err := parseStatuses([]byte(php), []byte(invalid)); err == nil {
			t.Errorf("accepted invalid status JSON %s", invalid)
		}
	}

	attr := `<?php return ['attributes' => ['a\'b' => 'one\\two\q', 'email' => 'email',],];`
	pairs, err := parseAttributes([]byte(attr))
	if err != nil {
		t.Fatal(err)
	}
	if want := [][2]string{{"a'b", `one\two\q`}, {"email", "email"}}; !slices.Equal(pairs, want) {
		t.Errorf("attributes = %v, want %v", pairs, want)
	}
	for _, invalid := range []string{
		`<?php return ['attributes' => ['x' => 'one', 'x' => 'two',],];`,
		`<?php return ['attributes' => ['x' => 'one', 'y' => 17,],];`,
		`<?php return ['attributes' => ['x' => 'one' 'y' => 'two',],];`,
		`<?php return ['attributes' => ['x' => '',],];`,
	} {
		if _, err := parseAttributes([]byte(invalid)); err == nil {
			t.Errorf("accepted invalid attributes PHP %s", invalid)
		}
	}
}

func pinFixture(t *testing.T, p *pin, files map[string]string) string {
	t.Helper()
	before := *p
	t.Cleanup(func() { *p = before })
	dir := commit(t, files)
	p.commit = gitIn(t, dir, "rev-parse", "HEAD")
	return dir
}

func TestGenerateTranslationBundles(t *testing.T) {
	native, list := packages(t)
	statuses := pinFixture(t, &statusesPin, map[string]string{
		"LICENSE.md": listLicenceText,
		statusPHP:    `<?php return ['0' => 'Unknown Error', '404' => 'Not Found'];`,
		statusJSON:   `{"Not Found":"Not Found","Unknown Error":"Unknown Error"}`,
	})
	attributes := pinFixture(t, &attributesPin, map[string]string{
		"LICENSE.md": listLicenceText,
		attributePHP: `<?php return ['attributes' => ['affiliate_url' => 'affiliate URL', 'email' => 'email',],];`,
	})
	library := pinFixture(t, &libraryPin, map[string]string{
		"LICENSE.md":              listLicenceText,
		"locales/en/default.json": `{}`,
		"locales/fr/default.json": `{"Not Found":"Non trouvé","affiliate URL":"URL d'affiliation","email":"<e-mail>"}`,
	})
	paths := checkouts{native, list, statuses, attributes, library}
	write(t, library, map[string]string{"locales/fr/default.json": "not JSON"})
	outputs, err := generate(paths)
	if err != nil {
		t.Fatal(err)
	}
	if len(outputs) != 7 {
		t.Fatalf("generated %d files, want seven", len(outputs))
	}
	root := t.TempDir()
	if err := writeOutputs(root, outputs); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputs(root, outputs); err != nil {
		t.Fatal(err)
	}
	wantBundles := map[string]string{
		statusBundlePath: `{"keys":[["0","Unknown Error"],["404","Not Found"]],"message_keys":["Not Found","Unknown Error"],"locales":{"en":["Not Found","Unknown Error"],"fr":["Non trouvé","Unknown Error"]}}`,
		attrBundlePath:   `{"keys":["affiliate_url","email"],"locales":{"en":["affiliate URL","email"],"fr":["URL d'affiliation","<e-mail>"]}}`,
	}
	for path, want := range wantBundles {
		compressed, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		if got := string(gunzip(t, compressed)); got != want {
			t.Errorf("%s contains %s, want %s", path, got, want)
		}
	}
	if err := os.Remove(filepath.Join(root, statusBundlePath)); err != nil {
		t.Fatal(err)
	}
	if err := checkOutputs(root, outputs); err == nil || !strings.Contains(err.Error(), statusBundlePath) {
		t.Errorf("missing status bundle: got %v", err)
	}

	paths.library = pinFixture(t, &libraryPin, map[string]string{
		"LICENSE.md": listLicenceText, "locales/en/default.json": `{}`, "locales/de/default.json": `{}`,
	})
	if _, err := generate(paths); err == nil || !strings.Contains(err.Error(), "library locales differ") {
		t.Errorf("different library locale set: got %v", err)
	}
	paths.library = pinFixture(t, &libraryPin, map[string]string{
		"LICENSE.md": listLicenceText, "locales/en/default.json": `{}`, "locales/fr/default.json": `{"Not Found":""}`,
	})
	if _, err := generate(paths); err == nil || !strings.Contains(err.Error(), "empty translation") {
		t.Errorf("empty translation: got %v", err)
	}
	paths.library = library
	if _, err := generate(paths); err == nil || !strings.Contains(err.Error(), "pinned "+libraryPin.pkg) {
		t.Errorf("unmatched library commit: got %v", err)
	}
	paths.library = pinFixture(t, &libraryPin, map[string]string{"LICENSE.md": "Proprietary"})
	if _, err := generate(paths); err == nil || !strings.Contains(err.Error(), "MIT") {
		t.Errorf("unlicensed library: got %v", err)
	}
}
