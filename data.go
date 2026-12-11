package locales

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"github.com/bowerbird-si/laravel-go-locales/internal/phpcmp"
)

// The bundle that internal/gen builds from the data files of laravel-lang/native-locale-names,
// and its record of where they came from.
//
//go:embed data/native-names.json.gz
var bundle []byte

//go:embed data/PROVENANCE.json
var provenance string

// Provenance returns data/PROVENANCE.json: where the bundled names and the Locale table come
// from, with the version and the commit of each package and the hash of every file.
func Provenance() string {
	return provenance
}

// maxText bounds the decompressed bundle. It holds under 400 KB; a gzip that expands past this
// isn't the one internal/gen wrote.
const maxText = 1 << 20

// errTooLarge is the gunzip error for a bundle that expands past maxText.
var errTooLarge = fmt.Errorf("larger than %d bytes", maxText)

// nameFile is one display locale: the name of every locale, in the order of the data.
type nameFile struct {
	names []string
	// ascending and descending order the names from A to Z and from Z to A, each built the first
	// time it is asked for. Equal names keep the order of the data in both, as PHP's stable sort
	// leaves them.
	ascending  func() []int
	descending func() []int
}

// nameTables is the decompressed bundle: the locales the names are for, once, and one nameFile
// per display locale.
type nameTables struct {
	// codes are the canonical codes, in the order of the data, which every file shares.
	codes []string
	// byCode gives a code its position in codes and in every file's names.
	byCode map[string]int
	// files are the display locales by name: _native and each canonical code.
	files map[string]*nameFile
	// native is the file of the native names.
	native *nameFile
	// byKey lists the positions of codes, sorted by code.
	byKey []int
}

// tables is the bundle, read the first time a name is asked for.
var tables = sync.OnceValue(loadTables)

// loadTables decompresses and reads the bundle. It is a constant of the binary that the tests
// compare with the PHP fixtures, so one that fails to decompress or parse, or that doesn't name
// every locale, is a packaging error: it panics at first use instead of making every lookup
// fallible.
func loadTables() *nameTables {
	text, err := gunzip(bundle)
	if err != nil {
		corrupt(err)
	}
	var raw map[string][][]string
	if err := json.Unmarshal(text, &raw); err != nil {
		corrupt(err)
	}

	t := &nameTables{files: make(map[string]*nameFile, len(raw))}
	native, ok := raw[NativeDisplay]
	if !ok {
		corrupt(fmt.Sprintf("no %s.json", NativeDisplay))
	}
	t.byCode = make(map[string]int, len(native))
	for _, pair := range native {
		// A JSON null reads as an empty string, so an empty value is no code or name either.
		if len(pair) != 2 || pair[0] == "" || pair[1] == "" {
			corrupt(fmt.Sprintf("%s.json has a row that isn't a code and a name", NativeDisplay))
		}
		if _, seen := t.byCode[pair[0]]; seen {
			corrupt(fmt.Sprintf("%s.json names %s twice", NativeDisplay, pair[0]))
		}
		if _, isLocale := LocaleOf(pair[0]); !isLocale {
			corrupt(fmt.Sprintf("%s.json names %s, which is no Locale", NativeDisplay, pair[0]))
		}
		t.byCode[pair[0]] = len(t.codes)
		t.codes = append(t.codes, pair[0])
	}
	if len(t.codes) != len(localeValues) {
		corrupt(fmt.Sprintf("%s.json names %d locales, the Locale enum has %d", NativeDisplay, len(t.codes), len(localeValues)))
	}

	for display, pairs := range raw {
		if display != NativeDisplay {
			if _, isLocale := LocaleOf(display); !isLocale {
				corrupt(fmt.Sprintf("the bundle names locales in %s, which is no Locale", display))
			}
		}
		if len(pairs) != len(t.codes) {
			corrupt(fmt.Sprintf("%s.json names %d locales, %s.json names %d", display, len(pairs), NativeDisplay, len(t.codes)))
		}
		file := &nameFile{names: make([]string, len(t.codes))}
		placed := make([]bool, len(t.codes))
		for _, pair := range pairs {
			if len(pair) != 2 || pair[0] == "" || pair[1] == "" {
				corrupt(fmt.Sprintf("%s.json has a row that isn't a code and a name", display))
			}
			i, ok := t.byCode[pair[0]]
			if !ok {
				corrupt(fmt.Sprintf("%s.json names %s, which %s.json doesn't", display, pair[0], NativeDisplay))
			}
			if placed[i] {
				corrupt(fmt.Sprintf("%s.json names %s twice", display, pair[0]))
			}
			placed[i], file.names[i] = true, pair[1]
		}
		t.files[display] = file
	}
	for _, locale := range localeValues {
		if t.files[string(locale)] == nil {
			corrupt(fmt.Sprintf("no names for %s", locale))
		}
	}
	t.native = t.files[NativeDisplay]

	t.byKey = sortedPositions(len(t.codes), func(i, j int) int { return phpcmp.Compare(t.codes[i], t.codes[j]) })
	for _, file := range t.files {
		names := file.names
		file.ascending = sync.OnceValue(func() []int {
			return sortedPositions(len(names), func(i, j int) int { return phpcmp.Compare(names[i], names[j]) })
		})
		file.descending = sync.OnceValue(func() []int {
			return sortedPositions(len(names), func(i, j int) int { return phpcmp.Compare(names[j], names[i]) })
		})
	}
	return t
}

// sortedPositions returns the positions 0 to n-1 in the order cmp gives them. Equal values keep
// their order.
func sortedPositions(n int, cmp func(i, j int) int) []int {
	positions := make([]int, n)
	for i := range positions {
		positions[i] = i
	}
	phpcmp.SortFunc(positions, cmp)
	return positions
}

// file gives the names of a display locale, and false for a display locale without names.
func (t *nameTables) file(display string) (*nameFile, bool) {
	file, ok := t.files[display]
	return file, ok
}

// list returns the names of the file in the order positions gives their codes. nil positions is
// the order of the data.
func (f *nameFile) list(positions []int) []LocaleName {
	t := tables()
	size := len(t.codes)
	if positions != nil {
		size = len(positions)
	}
	list := make([]LocaleName, size)
	for i := range list {
		position := i
		if positions != nil {
			position = positions[i]
		}
		list[i] = LocaleName{Code: t.codes[position], Name: f.names[position]}
	}
	return list
}

// gunzip decompresses the bundle, and refuses one that expands past maxText.
func gunzip(compressed []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	text, err := io.ReadAll(io.LimitReader(reader, maxText+1))
	if err != nil {
		return nil, err
	}
	if len(text) > maxText {
		return nil, errTooLarge
	}
	return text, reader.Close()
}

// corrupt stops because the bundle isn't what internal/gen wrote. Unreachable otherwise; see
// loadTables.
func corrupt(reason any) {
	panic(fmt.Sprintf("locales: the embedded locale names are corrupt: %v", reason))
}
