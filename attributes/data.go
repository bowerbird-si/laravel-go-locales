package attributes

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sync"
)

//go:embed data/attributes.json.gz
var bundle []byte

//go:embed data/PROVENANCE.json
var provenance string

// Provenance returns the JSON record of the pinned PHP validation.php and library dictionaries
// that supplied the bundled labels, with their versions, commits and file hashes.
func Provenance() string {
	return provenance
}

const maxText = 2 << 20

type attributeTables struct {
	Keys    []string            `json:"keys"`
	Locales map[string][]string `json:"locales"`

	codes []string
	byKey map[string]int
}

var tables = sync.OnceValue(func() *attributeTables {
	t, err := loadTables(bundle)
	if err != nil {
		panic(fmt.Sprintf("attributes: the embedded validation attributes are corrupt: %v", err))
	}
	return t
})

func loadTables(compressed []byte) (*attributeTables, error) {
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	text, err := io.ReadAll(io.LimitReader(reader, maxText+1))
	if err != nil {
		_ = reader.Close()
		return nil, err
	}
	if len(text) > maxText {
		_ = reader.Close()
		return nil, fmt.Errorf("larger than %d bytes", maxText)
	}
	if err := reader.Close(); err != nil {
		return nil, err
	}
	var t attributeTables
	if err := json.Unmarshal(text, &t); err != nil {
		return nil, err
	}
	if len(t.Keys) != 127 || len(t.Locales) != 129 || t.Locales[DefaultLocale] == nil {
		return nil, fmt.Errorf("expected 127 keys and 129 locales including %q", DefaultLocale)
	}
	t.byKey = make(map[string]int, len(t.Keys))
	for i, key := range t.Keys {
		if _, seen := t.byKey[key]; key == "" || seen {
			return nil, fmt.Errorf("empty or duplicate attribute key %q", key)
		}
		t.byKey[key] = i
	}
	for code, rows := range t.Locales {
		if code == "" || len(rows) != len(t.Keys) || slices.Contains(rows, "") {
			return nil, fmt.Errorf("invalid labels for locale %q", code)
		}
		t.codes = append(t.codes, code)
	}
	slices.Sort(t.codes)
	return &t, nil
}

func (t *attributeTables) rows(locale string) []string {
	if rows := t.Locales[locale]; rows != nil {
		return rows
	}
	return t.Locales[DefaultLocale]
}
