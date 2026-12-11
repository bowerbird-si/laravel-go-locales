// Package fixtures reads the shared PHP parity fixtures for this module's tests. It is test
// support: nothing outside a test imports it.
package fixtures

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Set holds the cases of the fixtures by id: what PHP answered for one call.
type Set map[string]json.RawMessage

// notCases are the files that hold no cases: the manifest and the inventory.
var notCases = []string{"manifest.json", "inventory.json"}

// Load reads every case of the .json and .jsonl files in dir. The test fails when two cases share
// an id.
func Load(t testing.TB, dir string) Set {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	set := Set{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || slices.Contains(notCases, name) ||
			!(strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".jsonl")) {
			continue // SOURCE and .gitkeep are not fixtures
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		var rows []json.RawMessage
		if strings.HasSuffix(name, ".jsonl") {
			for _, line := range bytes.Split(data, []byte("\n")) {
				if len(bytes.TrimSpace(line)) > 0 {
					rows = append(rows, line)
				}
			}
		} else {
			var document struct {
				Cases []json.RawMessage `json:"cases"`
			}
			if err := json.Unmarshal(data, &document); err != nil {
				t.Fatalf("fixture %s: %v", name, err)
			}
			rows = document.Cases
		}
		for _, row := range rows {
			var id string
			if err := json.Unmarshal(row, &struct {
				ID *string `json:"id"`
			}{&id}); err != nil || id == "" {
				t.Fatalf("fixture %s: a case has no id: %v", name, err)
			}
			var value struct {
				Value json.RawMessage `json:"value"`
			}
			if err := json.Unmarshal(row, &value); err != nil {
				t.Fatalf("fixture %s, case %s: %v", name, id, err)
			}
			if _, twice := set[id]; twice {
				t.Fatalf("two cases share the id %s", id)
			}
			set[id] = value.Value
		}
	}
	return set
}

// Get decodes the value of a case.
func (s Set) Get(t testing.TB, id string) any {
	t.Helper()
	raw, ok := s[id]
	if !ok {
		t.Fatalf("no case %s", id)
	}
	return Decode(t, raw, "case "+id)
}

// StartingWith returns the cases whose id starts with prefix, in id order, each without the prefix.
func (s Set) StartingWith(prefix string) iter2 {
	ids := make([]string, 0, len(s))
	for id := range s {
		if strings.HasPrefix(id, prefix) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return iter2{set: s, ids: ids, prefix: prefix}
}

// iter2 walks the cases of StartingWith.
type iter2 struct {
	set    Set
	ids    []string
	prefix string
}

// All calls fn for every case; the test fails when one has no value.
func (it iter2) All(t testing.TB, fn func(rest, id string, value any)) {
	t.Helper()
	for _, id := range it.ids {
		fn(strings.TrimPrefix(id, it.prefix), id, it.set.Get(t, id))
	}
}

// Count is the number of cases the iterator walks.
func (it iter2) Count() int { return len(it.ids) }

// Decode reads fixture JSON into plain Go values: objects as maps, in any order.
func Decode(t testing.TB, raw json.RawMessage, what string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	return value
}

// JSON gives a Go value as the fixtures hold one, so that the two compare: it marshals v and
// reads the result back.
func JSON(t testing.TB, v any) any {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshalling %T: %v", v, err)
	}
	return Decode(t, data, "the port's answer")
}

// Show renders a value for a failure message.
func Show(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%#v", v)
	}
	return string(data)
}

// Equal fails the test when the port's answer differs from PHP's, naming the case.
func Equal(t testing.TB, got, php any, id string) {
	t.Helper()
	got = JSON(t, got)
	if !reflect.DeepEqual(got, php) {
		t.Errorf("case %s: the port gives %s, PHP gives %s", id, Show(got), Show(php))
	}
}

// Object returns v as a JSON object.
func Object(v any) map[string]any {
	object, _ := v.(map[string]any)
	return object
}

// String returns v as a JSON string, and "" for anything else.
func String(v any) string {
	s, _ := v.(string)
	return s
}

// List returns v as a JSON list, and nil for anything else.
func List(v any) []any {
	list, _ := v.([]any)
	return list
}

// Bool returns v as a JSON boolean.
func Bool(v any) bool {
	b, _ := v.(bool)
	return b
}
