package httpstatuses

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

//go:embed data/http-statuses.json.gz
var bundle []byte

//go:embed data/PROVENANCE.json
var provenance string

// Provenance returns the JSON record of the pinned PHP status files and library dictionaries
// that supplied the bundled messages, with their versions, commits and file hashes.
func Provenance() string {
	return provenance
}

const maxText = 2 << 20

type statusTables struct {
	Keys        [][]string          `json:"keys"`
	MessageKeys []string            `json:"message_keys"`
	Locales     map[string][]string `json:"locales"`

	codes     []string
	byKey     map[string]int
	byMessage map[string]int
}

var tables = sync.OnceValue(func() *statusTables {
	t, err := loadTables(bundle)
	if err != nil {
		panic(fmt.Sprintf("httpstatuses: the embedded HTTP status messages are corrupt: %v", err))
	}
	return t
})

func loadTables(compressed []byte) (*statusTables, error) {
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
	var t statusTables
	if err := json.Unmarshal(text, &t); err != nil {
		return nil, err
	}
	if len(t.Keys) != 78 || len(t.MessageKeys) != 76 || len(t.Locales) != 129 || t.Locales[DefaultLocale] == nil {
		return nil, fmt.Errorf("expected 78 status keys, 76 message keys and 129 locales including %q", DefaultLocale)
	}
	t.byMessage = make(map[string]int, len(t.MessageKeys))
	for i, phrase := range t.MessageKeys {
		if _, seen := t.byMessage[phrase]; phrase == "" || seen {
			return nil, fmt.Errorf("empty or duplicate message key %q", phrase)
		}
		t.byMessage[phrase] = i
	}
	t.byKey = make(map[string]int, len(t.Keys))
	used := make([]bool, len(t.MessageKeys))
	for _, pair := range t.Keys {
		if len(pair) != 2 || pair[0] == "" {
			return nil, fmt.Errorf("invalid status key and phrase pair %q", pair)
		}
		if _, seen := t.byKey[pair[0]]; seen {
			return nil, fmt.Errorf("duplicate status key %q", pair[0])
		}
		i, ok := t.byMessage[pair[1]]
		if !ok {
			return nil, fmt.Errorf("unknown phrase %q for status key %q", pair[1], pair[0])
		}
		t.byKey[pair[0]] = i
		used[i] = true
	}
	if _, ok := t.byKey[UnknownErrorKey]; !ok || slices.Contains(used, false) {
		return nil, fmt.Errorf("missing unknown-error key or status for a message phrase")
	}
	for code, rows := range t.Locales {
		if code == "" || len(rows) != len(t.MessageKeys) || slices.Contains(rows, "") {
			return nil, fmt.Errorf("invalid messages for locale %q", code)
		}
		t.codes = append(t.codes, code)
	}
	slices.Sort(t.codes)
	return &t, nil
}

func (t *statusTables) rows(locale string) []string {
	if rows := t.Locales[locale]; rows != nil {
		return rows
	}
	return t.Locales[DefaultLocale]
}
