package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	statusesPin = pin{
		pkg:     "laravel-lang/http-statuses",
		version: "20.3.1",
		commit:  "db2dea20bca4f4d3038152f2df9d9b3ac3e6f0d1",
		url:     "https://github.com/Laravel-Lang/http-statuses",
		licence: "LICENSE.md",
	}
	attributesPin = pin{
		pkg:     "laravel-lang/attributes",
		version: "20.3.1",
		commit:  "b59f4b4d94ebaae6edff50f1e77300d9f298d2b0",
		url:     "https://github.com/Laravel-Lang/attributes",
		licence: "LICENSE.md",
	}
	libraryPin = pin{
		pkg:     "laravel-lang/library",
		version: "20.3.1",
		commit:  "1181b800218b37985e338792c71405d5c741f4a6",
		url:     "https://github.com/Laravel-Lang/library",
		licence: "LICENSE.md",
	}
)

const (
	statusPHP        = "source/http-statuses.php"
	statusJSON       = "source/http-statuses.json"
	attributePHP     = "source/validation.php"
	statusBundlePath = "httpstatuses/data/http-statuses.json.gz"
	attrBundlePath   = "attributes/data/attributes.json.gz"
)

type statusTranslations struct {
	Keys        [][2]string         `json:"keys"`
	MessageKeys []string            `json:"message_keys"`
	Locales     map[string][]string `json:"locales"`
}

type attributeTranslations struct {
	Keys    []string            `json:"keys"`
	Locales map[string][]string `json:"locales"`
}

func generateTranslations(statusDir, attrDir, libraryDir string, enum [][2]string) ([]output, error) {
	statuses, err := openTranslationSource(statusDir, statusesPin)
	if err != nil {
		return nil, err
	}
	attributes, err := openTranslationSource(attrDir, attributesPin)
	if err != nil {
		return nil, err
	}
	library, err := openTranslationSource(libraryDir, libraryPin)
	if err != nil {
		return nil, err
	}

	statusPHPBytes, err := statuses.read(statusPHP)
	if err != nil {
		return nil, err
	}
	statusJSONBytes, err := statuses.read(statusJSON)
	if err != nil {
		return nil, err
	}
	statusKeys, phrases, err := parseStatuses(statusPHPBytes, statusJSONBytes)
	if err != nil {
		return nil, err
	}
	// PHP's LaravelLang\Filesystem::storeArray sorts published files with ksort().
	slices.SortFunc(statusKeys, func(a, b [2]string) int { return strings.Compare(a[0], b[0]) })
	slices.Sort(phrases)
	attrBytes, err := attributes.read(attributePHP)
	if err != nil {
		return nil, err
	}
	attrPairs, err := parseAttributes(attrBytes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", attributePHP, err)
	}
	slices.SortFunc(attrPairs, func(a, b [2]string) int { return strings.Compare(a[0], b[0]) })

	statusBundle := statusTranslations{statusKeys, phrases, make(map[string][]string, len(enum))}
	attrBundle := attributeTranslations{codesOf(attrPairs), make(map[string][]string, len(enum))}
	attrEnglish := make([]string, len(attrPairs))
	for i, pair := range attrPairs {
		attrEnglish[i] = pair[1]
	}

	codes := make([]string, len(enum))
	for i, entry := range enum {
		codes[i] = entry[1]
	}
	if err := library.eachLocale(codes, func(locale string, dict map[string]string) error {
		statusRows, err := translate(dict, phrases)
		if err != nil {
			return err
		}
		attrRows, err := translate(dict, attrEnglish)
		if err != nil {
			return err
		}
		statusBundle.Locales[locale], attrBundle.Locales[locale] = statusRows, attrRows
		return nil
	}); err != nil {
		return nil, err
	}

	statusOut, err := translationOutputs(statusBundle, statusBundlePath,
		"one gzip-compressed JSON object: status key/English phrase pairs and JSON message keys in published ksort() order, then translations by locale in message-key order",
		len(codes), len(statusKeys), len(phrases), statuses, library)
	if err != nil {
		return nil, err
	}
	attrOut, err := translationOutputs(attrBundle, attrBundlePath,
		"one gzip-compressed JSON object: attribute keys in published ksort() order and translations by locale in key order",
		len(codes), len(attrPairs), 0, attributes, library)
	if err != nil {
		return nil, err
	}
	return append(statusOut, attrOut...), nil
}

type translationSource struct {
	source
	files map[string]string
}

func openTranslationSource(dir string, p pin) (translationSource, error) {
	src, err := verify(dir, p)
	if err != nil {
		return translationSource{}, err
	}
	if err := checkLicence(src); err != nil {
		return translationSource{}, err
	}
	return translationSource{src, make(map[string]string)}, nil
}

func (s translationSource) read(path string) ([]byte, error) {
	raw, err := s.readFile(path)
	if err != nil {
		return nil, err
	}
	s.files[path] = sha256Hex(raw)
	return raw, nil
}

func (s translationSource) eachLocale(codes []string, visit func(string, map[string]string) error) error {
	dirs, err := s.list("locales")
	if err != nil {
		return err
	}
	codes = slices.Clone(codes)
	slices.Sort(codes)
	slices.Sort(dirs)
	if !slices.Equal(dirs, codes) {
		return fmt.Errorf("library locales differ from src/Locale.php (library only: %v; enum only: %v)",
			without(dirs, codes), without(codes, dirs))
	}
	for _, locale := range dirs {
		path := "locales/" + locale + "/default.json"
		raw, err := s.read(path)
		if err != nil {
			return err
		}
		var dict map[string]string
		if err := json.Unmarshal(raw, &dict); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if dict == nil {
			return fmt.Errorf("%s: expected a JSON object", path)
		}
		if err := visit(locale, dict); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return nil
}

func without(values, excluded []string) []string {
	var difference []string
	for _, value := range values {
		if _, found := slices.BinarySearch(excluded, value); !found {
			difference = append(difference, value)
		}
	}
	return difference
}

// translate follows Publisher's UpdateCommand::translate: a missing dictionary key keeps the
// English source string.
func translate(dict map[string]string, english []string) ([]string, error) {
	rows := make([]string, len(english))
	for i, phrase := range english {
		value, ok := dict[phrase]
		if !ok {
			value = phrase
		}
		if value == "" {
			return nil, fmt.Errorf("empty translation for %q", phrase)
		}
		rows[i] = value
	}
	return rows, nil
}

var (
	statusReturn = regexp.MustCompile(`\breturn\s*\[`)
	attrReturn   = regexp.MustCompile(`\breturn\s*\[\s*'attributes'\s*=>\s*\[`)
	phpPair      = regexp.MustCompile(`^'((?:[^'\\]|\\.)*)'\s*=>\s*'((?:[^'\\]|\\.)*)'`)
	phpUnescape  = strings.NewReplacer(`\\`, `\`, `\'`, `'`)
)

func parseStatuses(php, jsonSource []byte) ([][2]string, []string, error) {
	keys, err := parsePHPList(php, statusReturn, "];")
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", statusPHP, err)
	}
	if !json.Valid(jsonSource) {
		return nil, nil, fmt.Errorf("%s: invalid JSON", statusJSON)
	}
	pairs, err := namePairs(jsonSource)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", statusJSON, err)
	}
	english := make(map[string]struct{}, len(keys))
	for _, pair := range keys {
		english[pair[1]] = struct{}{}
	}
	for _, pair := range pairs {
		if _, ok := english[pair[0]]; !ok || pair[0] != pair[1] {
			return nil, nil, fmt.Errorf("%s: %q must be an English phrase from %s with itself as the value", statusJSON, pair[0], statusPHP)
		}
		delete(english, pair[0])
	}
	if len(english) > 0 {
		return nil, nil, fmt.Errorf("%s: missing phrases from %s: %q", statusJSON, statusPHP, slices.Sorted(maps.Keys(english)))
	}
	return keys, codesOf(pairs), nil
}

func parseAttributes(php []byte) ([][2]string, error) {
	return parsePHPList(php, attrReturn, "],];")
}

// parsePHPList reads the single-quoted pairs in the pinned source's return array. The parser
// checks that all of the array was read, so an unfamiliar entry can't silently disappear.
func parsePHPList(php []byte, start *regexp.Regexp, end string) ([][2]string, error) {
	body := start.FindIndex(php)
	if body == nil {
		return nil, fmt.Errorf("no matching return array")
	}
	rest := strings.TrimSpace(string(php[body[1]:]))
	var pairs [][2]string
	seen := map[string]bool{}
	for {
		match := phpPair.FindStringSubmatch(rest)
		if match == nil {
			break
		}
		key, value := phpUnescape.Replace(match[1]), phpUnescape.Replace(match[2])
		if key == "" || value == "" || seen[key] {
			return nil, fmt.Errorf("empty key or value, or duplicate key %q", key)
		}
		seen[key] = true
		pairs = append(pairs, [2]string{key, value})
		rest = strings.TrimSpace(rest[len(match[0]):])
		if !strings.HasPrefix(rest, ",") {
			break
		}
		rest = strings.TrimSpace(rest[1:])
	}
	if len(pairs) == 0 || strings.Join(strings.Fields(rest), "") != end {
		return nil, fmt.Errorf("expected a non-empty array of single-quoted string pairs")
	}
	return pairs, nil
}

type sourceProvenance struct {
	Package string            `json:"package"`
	Version string            `json:"version"`
	Commit  string            `json:"commit"`
	License string            `json:"license"`
	URL     string            `json:"url"`
	Files   map[string]string `json:"files"`
}

type translationProvenance struct {
	Generator string             `json:"generator"`
	Format    string             `json:"format"`
	Sources   []sourceProvenance `json:"sources"`
	Bundle    struct {
		Path       string `json:"path"`
		SHA256     string `json:"sha256"`
		TextSHA256 string `json:"text_sha256"`
		Bytes      int    `json:"bytes"`
		Locales    int    `json:"locales"`
		Keys       int    `json:"keys"`
		Messages   int    `json:"messages,omitempty"`
	} `json:"bundle"`
	Gzip struct {
		Level int `json:"level"`
		MTime int `json:"mtime"`
	} `json:"gzip"`
}

func translationOutputs(data any, bundlePath, format string, locales, keys, messages int, sources ...translationSource) ([]output, error) {
	text, err := marshal(data, "")
	if err != nil {
		return nil, err
	}
	compressed, err := gzipBytes(text)
	if err != nil {
		return nil, err
	}

	doc := translationProvenance{Generator: "internal/gen", Format: format}
	for _, src := range sources {
		doc.Sources = append(doc.Sources, sourceProvenance{
			Package: src.pin.pkg, Version: src.pin.version, Commit: src.commit,
			License: "MIT", URL: src.pin.url, Files: src.files,
		})
	}
	doc.Bundle.Path, doc.Bundle.SHA256, doc.Bundle.TextSHA256 = bundlePath, sha256Hex(compressed), sha256Hex(text)
	doc.Bundle.Bytes, doc.Bundle.Locales, doc.Bundle.Keys, doc.Bundle.Messages = len(text), locales, keys, messages
	doc.Gzip.Level = gzip.BestCompression
	provenance, err := marshal(doc, "    ")
	if err != nil {
		return nil, err
	}
	return []output{{bundlePath, compressed}, {path.Dir(bundlePath) + "/PROVENANCE.json", append(provenance, '\n')}}, nil
}
