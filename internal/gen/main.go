// Command gen builds the bundled data and the generated tables of this module.
//
// It reads the PHP packages this module bundles, each from a Git checkout at the release
// pinned below, and writes:
//
//   - data/native-names.json.gz: the JSON files of laravel-lang/native-locale-names, each as the
//     pairs of code and name in the file's own order, keyed by its display locale;
//   - data/PROVENANCE.json: where those files came from, and the hashes of them and of the bundle;
//   - httpstatuses/data/ and attributes/data/: translated data and its provenance;
//   - locale_gen.go: the Locale constants, in the order PHP declares the cases.
//
// Run it from the module root, with a checkout of each package at its pinned commit:
//
//	go run ./internal/gen -native-names /path/to/native-locale-names -locale-list /path/to/locale-list \
//	    -http-statuses /path/to/http-statuses -attributes /path/to/attributes -library /path/to/library
//	go run ./internal/gen -check   # fails when the committed files are not what gen would write
//
// The data of laravel-lang/locale-names is not bundled: every row of it is two rows of
// native-locale-names (native is the _native file's name, localized the display locale's), and
// the package's tests prove that against the PHP fixtures, for all 130 display locales.
//
// The gzip output depends on Go's compress/flate; regenerate every file with one Go release.
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// pin is a release this module follows. gen reads a package from a checkout at that commit, and
// from nowhere else.
type pin struct {
	pkg     string // the Composer package
	version string // the release
	commit  string // the full SHA of the release's commit
	url     string // the repository
	licence string // the file that states the licence
}

// The releases the bundle and the Locale table come from.
var (
	nativePin = pin{
		pkg:     "laravel-lang/native-locale-names",
		version: "2.10.0",
		commit:  "29d247897855a7bff9910090c94a262e7933d86d",
		url:     "https://github.com/Laravel-Lang/native-locale-names",
		licence: "LICENSE",
	}
	listPin = pin{
		pkg:     "laravel-lang/locale-list",
		version: "20.3.1",
		commit:  "a8c832b7f5c0eadc649c075c25f84be811348a6a",
		url:     "https://github.com/Laravel-Lang/locale-list",
		licence: "LICENSE.md",
	}
)

const (
	// nativeDisplay is the display locale whose file holds the native names.
	nativeDisplay = "_native"

	bundlePath     = "data/native-names.json.gz"
	provenancePath = "data/PROVENANCE.json"
	tablePath      = "locale_gen.go"
)

// identifier is a Go identifier that starts with an upper-case letter. A case of PHP's Locale
// enum names a constant, so its name has to be one.
var identifier = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)

// caseDeclaration is a case of PHP's backed enum: a name and its string value.
var caseDeclaration = regexp.MustCompile(`\bcase\s+(\w+)\s*=\s*'([^']+)';`)

// mitLicence is what the packages' licence files say of their licence.
var mitLicence = []byte("MIT License")

func main() {
	native := checkoutFlag("native-names", "LOCALES_NATIVE_NAMES", nativePin)
	list := checkoutFlag("locale-list", "LOCALES_LOCALE_LIST", listPin)
	statuses := checkoutFlag("http-statuses", "LOCALES_HTTP_STATUSES", statusesPin)
	attributes := checkoutFlag("attributes", "LOCALES_ATTRIBUTES", attributesPin)
	library := checkoutFlag("library", "LOCALES_LIBRARY", libraryPin)
	check := flag.Bool("check", false, "compare the committed files with what gen would write, and write nothing")
	flag.Parse()
	paths := checkouts{*native, *list, *statuses, *attributes, *library}
	if slices.Contains([]string{paths.native, paths.list, paths.statuses, paths.attributes, paths.library}, "") {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(paths, *check); err != nil {
		fmt.Fprintln(os.Stderr, "gen: "+err.Error())
		os.Exit(1)
	}
}

type checkouts struct {
	native, list, statuses, attributes, library string
}

func checkoutFlag(name, env string, p pin) *string {
	help := fmt.Sprintf("Git checkout of %s %s at its pinned commit (default: $%s)", p.pkg, p.version, env)
	return flag.String(name, os.Getenv(env), help)
}

func run(paths checkouts, check bool) error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	outputs, err := generate(paths)
	if err != nil {
		return err
	}
	if check {
		if err := checkOutputs(root, outputs); err != nil {
			return err
		}
		fmt.Println("the generated files are what gen writes")
		return nil
	}
	if err := writeOutputs(root, outputs); err != nil {
		return err
	}
	for _, out := range outputs {
		fmt.Printf("wrote %s (%d bytes)\n", out.path, len(out.data))
	}
	return nil
}

// moduleRoot is the nearest directory above the working directory that holds go.mod.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above the working directory; run gen from the module root")
		}
		dir = parent
	}
}

type output struct {
	path string
	data []byte
}

// generate reads the packages at their pinned commits and builds every generated file.
func generate(paths checkouts) ([]output, error) {
	outputs, enum, err := generateNames(paths.native, paths.list)
	if err != nil {
		return nil, err
	}
	translations, err := generateTranslations(paths.statuses, paths.attributes, paths.library, enum)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, translations...)
	sortOutputs(outputs)
	return outputs, nil
}

func sortOutputs(outputs []output) {
	slices.SortFunc(outputs, func(a, b output) int { return strings.Compare(a.path, b.path) })
}

// generateNames builds the native names and Locale table and returns the enum for checking the
// library's locale set.
func generateNames(nativeDir, listDir string) ([]output, [][2]string, error) {
	native, err := verify(nativeDir, nativePin)
	if err != nil {
		return nil, nil, err
	}
	list, err := verify(listDir, listPin)
	if err != nil {
		return nil, nil, err
	}
	if err := checkLicence(native); err != nil {
		return nil, nil, err
	}
	if err := checkLicence(list); err != nil {
		return nil, nil, err
	}

	files, err := nativeNames(native)
	if err != nil {
		return nil, nil, err
	}
	enumSource, err := list.readFile("src/Locale.php")
	if err != nil {
		return nil, nil, err
	}
	enum, err := localeEnum(enumSource, files)
	if err != nil {
		return nil, nil, err
	}

	text, err := bundleText(files)
	if err != nil {
		return nil, nil, err
	}
	bundle, err := gzipBytes(text)
	if err != nil {
		return nil, nil, err
	}
	provenance, err := provenanceDoc(files, enumSource, text, bundle)
	if err != nil {
		return nil, nil, err
	}
	table, err := localeTable(enum)
	if err != nil {
		return nil, nil, err
	}

	outputs := []output{
		{path: bundlePath, data: bundle},
		{path: provenancePath, data: provenance},
		{path: tablePath, data: table},
	}
	sortOutputs(outputs)
	return outputs, enum, nil
}

// verify checks that dir is a Git checkout of the release p names, at p's commit, and returns it
// as a source to read from. Only then does gen read the release's files as Git objects, which no
// change to the working tree and no symlink can alter.
func verify(dir string, p pin) (source, error) {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return source{}, fmt.Errorf("%s is not a Git checkout: gen reads %s's files from the pinned commit's objects", dir, p.pkg)
	}
	src := source{dir: dir}
	head, err := src.git("rev-parse", "HEAD")
	if err != nil {
		return source{}, fmt.Errorf("git rev-parse HEAD in %s: %w", dir, err)
	}
	if head := strings.TrimSpace(string(head)); head != p.commit {
		return source{}, fmt.Errorf("%s is at commit %s, but the pinned %s %s is %s", dir, head, p.pkg, p.version, p.commit)
	}
	src.commit, src.pin = p.commit, p
	return src, nil
}

// checkLicence stops before any source is read unless the package at the pinned commit says it
// is MIT licensed, which is what lets its code and data be translated (STANDARDS.md section 2).
func checkLicence(src source) error {
	licence, err := src.readFile(src.pin.licence)
	if err != nil {
		return fmt.Errorf("%s of %s: %w", src.pin.licence, src.pin.pkg, err)
	}
	if !bytes.Contains(licence, mitLicence) {
		return fmt.Errorf("%s of %s at %s doesn't say it is MIT licensed: read STANDARDS.md section 2 before reading the package's source",
			src.pin.licence, src.pin.pkg, src.commit[:12])
	}
	return nil
}

// source reads a package's files from a commit that was verified, in a checkout the maintainer
// trusts: its Git metadata and the git executable are the maintainer's input, and nothing else
// takes part. Git's replacement objects are disabled for every read, so an object cannot stand in
// for another, and Git runs with gitEnv, so that no variable of the environment and no
// configuration outside the checkout selects what is read.
type source struct {
	dir    string
	commit string
	pin    pin
}

// git runs Git in the checkout with replacement objects disabled and with gitEnv.
func (s source) git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"--no-replace-objects", "-C", s.dir}, args...)...)
	cmd.Env = gitEnv()
	return cmd.Output()
}

// gitEnv is the environment the generator runs Git in: the process's own without any of Git's
// variables, GIT_DIR and GIT_WORK_TREE included, which would name another repository than the one
// given, and without Git's system and global configuration.
func gitEnv() []string {
	env := make([]string, 0, len(os.Environ())+3)
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			env = append(env, v)
		}
	}
	return append(env, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ATTR_NOSYSTEM=1")
}

// readFile returns the bytes of the file at path in the verified commit.
func (s source) readFile(path string) ([]byte, error) {
	out, err := s.git("show", s.commit+":"+path)
	if err != nil {
		return nil, fmt.Errorf("git show %s:%s: %w", s.commit[:12], path, err)
	}
	return out, nil
}

// list returns the names in dir of the verified commit, in Git's order.
func (s source) list(dir string) ([]string, error) {
	out, err := s.git("ls-tree", "--name-only", s.commit+":"+dir)
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s:%s: %w", s.commit[:12], dir, err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

// nativeFile is one data file of native-locale-names: the names of every locale as one display
// locale writes them, in the file's own order.
type nativeFile struct {
	display string
	pairs   [][2]string
	sha256  string
}

// nativeNames reads every data file of native-locale-names at its pinned commit, by display
// locale in name order. It stops when the files aren't what the package's tests assume: an
// object of string names by string code in each, and the same codes in the same order in all.
func nativeNames(src source) ([]nativeFile, error) {
	names, err := src.list("data")
	if err != nil {
		return nil, err
	}
	files := make([]nativeFile, 0, len(names))
	for _, name := range names {
		if name == "" || !strings.HasSuffix(name, ".json") {
			return nil, fmt.Errorf("data/%s is not a JSON file", name)
		}
		raw, err := src.readFile("data/" + name)
		if err != nil {
			return nil, err
		}
		pairs, err := namePairs(raw)
		if err != nil {
			return nil, fmt.Errorf("data/%s: %w", name, err)
		}
		files = append(files, nativeFile{
			display: strings.TrimSuffix(name, ".json"),
			pairs:   pairs,
			sha256:  sha256Hex(raw),
		})
	}
	slices.SortFunc(files, func(a, b nativeFile) int { return strings.Compare(a.display, b.display) })
	native := slices.IndexFunc(files, isNative)
	if native < 0 {
		return nil, fmt.Errorf("native-locale-names has no data/%s.json", nativeDisplay)
	}
	codes := codesOf(files[native].pairs)
	if len(codes) == 0 || hasDuplicate(codes) {
		return nil, fmt.Errorf("data/%s.json is empty or has a code twice", nativeDisplay)
	}
	for _, file := range files {
		if !slices.Equal(codesOf(file.pairs), codes) {
			return nil, fmt.Errorf("data/%s.json doesn't list the same codes in the same order as data/%s.json", file.display, nativeDisplay)
		}
	}
	return files, nil
}

// namePairs reads a data file as the pairs of code and name in its own order: an object whose
// keys and values are strings.
func namePairs(raw []byte) ([][2]string, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return nil, fmt.Errorf("is not a JSON object of codes and names")
	}
	var pairs [][2]string
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		code, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("has a key that isn't a string")
		}
		var name string
		if err := decoder.Decode(&name); err != nil {
			return nil, fmt.Errorf("has a name of %s that isn't a string", code)
		}
		pairs = append(pairs, [2]string{code, name})
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if decoder.More() {
		return nil, fmt.Errorf("holds more than one value")
	}
	return pairs, nil
}

// localeEnum reads the cases of PHP's Locale enum, in the order it declares them, and checks that
// they are exactly the locales the names are for and that each names a Go identifier of its own.
func localeEnum(php []byte, files []nativeFile) ([][2]string, error) {
	var enum [][2]string
	for _, m := range caseDeclaration.FindAllSubmatch(php, -1) {
		enum = append(enum, [2]string{string(m[1]), string(m[2])})
	}
	if len(enum) == 0 {
		return nil, fmt.Errorf("src/Locale.php declares no case")
	}
	var names, codes []string
	for _, c := range enum {
		if !identifier.MatchString(c[0]) {
			return nil, fmt.Errorf("the Locale enum's case %q is not a Go identifier", c[0])
		}
		names, codes = append(names, c[0]), append(codes, c[1])
	}
	if hasDuplicate(names) || hasDuplicate(codes) {
		return nil, fmt.Errorf("the Locale enum declares a name or a value twice")
	}
	named := codesOf(files[slices.IndexFunc(files, isNative)].pairs)
	slices.Sort(codes)
	slices.Sort(named)
	if !slices.Equal(codes, named) {
		return nil, fmt.Errorf("the Locale enum and data/%s.json list different locales", nativeDisplay)
	}
	return enum, nil
}

// isNative says whether file holds the native names.
func isNative(file nativeFile) bool { return file.display == nativeDisplay }

// bundleText is the bundle's JSON text: a map from display locale to the pairs of code and name
// in its file's order. Go writes a map's keys in sorted order.
func bundleText(files []nativeFile) ([]byte, error) {
	bundle := make(map[string][][]string, len(files))
	for _, file := range files {
		pairs := make([][]string, len(file.pairs))
		for i, pair := range file.pairs {
			pairs[i] = pair[:]
		}
		bundle[file.display] = pairs
	}
	return marshal(bundle, "")
}

// marshal writes v as JSON with indent, escaping nothing that JSON allows unescaped, without a
// final newline.
func marshal(v any, indent string) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", indent)
	if err := encoder.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// gzipBytes compresses text with the settings data/PROVENANCE.json records.
func gzipBytes(text []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := writer.Write(text); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// provenance is data/PROVENANCE.json: where the bundle and the Locale table come from, with the
// hash of every file that took part.
type provenance struct {
	Generator string `json:"generator"`
	Format    string `json:"format"`
	Source    struct {
		Package string            `json:"package"`
		Version string            `json:"version"`
		Commit  string            `json:"commit"`
		License string            `json:"license"`
		URL     string            `json:"url"`
		Path    string            `json:"path"`
		Files   map[string]string `json:"files"`
	} `json:"source"`
	Enum struct {
		Package string `json:"package"`
		Version string `json:"version"`
		Commit  string `json:"commit"`
		License string `json:"license"`
		URL     string `json:"url"`
		Path    string `json:"path"`
		SHA256  string `json:"sha256"`
	} `json:"enum"`
	Bundle struct {
		Path           string `json:"path"`
		SHA256         string `json:"sha256"`
		TextSHA256     string `json:"text_sha256"`
		Bytes          int    `json:"bytes"`
		DisplayLocales int    `json:"display_locales"`
		Rows           int    `json:"rows"`
	} `json:"bundle"`
	Gzip struct {
		Level int `json:"level"`
		MTime int `json:"mtime"`
	} `json:"gzip"`
}

// provenanceDoc writes data/PROVENANCE.json: four spaces of indentation and a final newline.
func provenanceDoc(files []nativeFile, enumSource, text, bundle []byte) ([]byte, error) {
	var doc provenance
	doc.Generator = "internal/gen"
	doc.Format = "one gzip-compressed JSON object: display locale -> [[code, name], ...], " +
		"the files in name order and each file in its own order"
	doc.Source.Package, doc.Source.Version, doc.Source.Commit = nativePin.pkg, nativePin.version, nativePin.commit
	doc.Source.License, doc.Source.URL, doc.Source.Path = "MIT", nativePin.url, "data/*.json"
	doc.Source.Files = make(map[string]string, len(files))
	rows := 0
	for _, file := range files {
		doc.Source.Files[file.display+".json"] = file.sha256
		rows += len(file.pairs)
	}
	doc.Enum.Package, doc.Enum.Version, doc.Enum.Commit = listPin.pkg, listPin.version, listPin.commit
	doc.Enum.License, doc.Enum.URL, doc.Enum.Path = "MIT", listPin.url, "src/Locale.php"
	doc.Enum.SHA256 = sha256Hex(enumSource)
	doc.Bundle.Path, doc.Bundle.SHA256, doc.Bundle.TextSHA256 = bundlePath, sha256Hex(bundle), sha256Hex(text)
	doc.Bundle.Bytes, doc.Bundle.DisplayLocales, doc.Bundle.Rows = len(text), len(files), rows
	doc.Gzip.Level, doc.Gzip.MTime = gzip.BestCompression, 0
	data, err := marshal(doc, "    ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// localeTable writes locale_gen.go: the constants, the order of PHP's cases and their names.
func localeTable(enum [][2]string) ([]byte, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by internal/gen. DO NOT EDIT.\n//\n"+
		"// Source: the Locale enum of %s %s (commit %s), %s.\n"+
		"// Licence: MIT. Its notice is in NOTICE at the module root.\n\npackage locales\n\n",
		listPin.pkg, listPin.version, listPin.commit, listPin.url)
	fmt.Fprintf(&b, "// The locales of the Laravel-Lang project, in the order PHP declares the cases of\n"+
		"// LaravelLang\\LocaleList\\Locale. Each constant is named after PHP's case.\nconst (\n")
	for _, c := range enum {
		fmt.Fprintf(&b, "\t%s Locale = %s\n", c[0], strconv.Quote(c[1]))
	}
	fmt.Fprintf(&b, ")\n\n// localeValues lists every locale in PHP's order. PHP: Locale::cases().\nvar localeValues = [...]Locale{\n")
	for _, c := range enum {
		fmt.Fprintf(&b, "\t%s,\n", c[0])
	}
	fmt.Fprintf(&b, "}\n\n// localeNames gives each locale the name PHP declares its case under. PHP:\n"+
		"// Locale::French->name.\nvar localeNames = map[Locale]string{\n")
	for _, c := range enum {
		fmt.Fprintf(&b, "\t%s: %s,\n", c[0], strconv.Quote(c[0]))
	}
	fmt.Fprintf(&b, "}\n")
	source, err := format.Source([]byte(b.String()))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tablePath, err)
	}
	return source, nil
}

// writeOutputs writes every generated file, readable by everyone as a checkout would hold it,
// whatever the umask of the maintainer who runs gen.
func writeOutputs(root string, outputs []output) error {
	for _, out := range outputs {
		path := filepath.Join(root, out.path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, out.data, 0o644); err != nil {
			return err
		}
		if err := os.Chmod(path, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// checkOutputs fails when a committed file differs from what gen would write.
func checkOutputs(root string, outputs []output) error {
	var problems []string
	for _, out := range outputs {
		committed, err := os.ReadFile(filepath.Join(root, out.path))
		switch {
		case err != nil:
			problems = append(problems, out.path+": "+err.Error())
		case !bytes.Equal(committed, out.data):
			problems = append(problems, out.path+" differs from what gen would write")
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}

// codesOf lists the codes of a file's pairs, in order.
func codesOf(pairs [][2]string) []string {
	codes := make([]string, len(pairs))
	for i, pair := range pairs {
		codes[i] = pair[0]
	}
	return codes
}

// hasDuplicate says whether a value comes twice in values.
func hasDuplicate(values []string) bool {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			return true
		}
		seen[value] = struct{}{}
	}
	return false
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
