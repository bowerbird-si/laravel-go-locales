package httpstatuses_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/bowerbird-si/laravel-go-locales/httpstatuses"
)

func TestStatusLookups(t *testing.T) {
	for _, test := range []struct {
		locale, key, want string
	}{
		{"fr", "404", "Non trouvé"},
		{"fr", "418", "Je suis une théière"},
		{"fr", "0", "Erreur inconnue"},
		{"fr", "520", "Erreur inconnue"},
		{"fr", httpstatuses.UnknownErrorKey, "Erreur inconnue"},
		{"", "404", "Not Found"},
		{"zz", "404", "Not Found"},
		{"FR", "404", "Not Found"},
		{"fr", "0404", ""},
		{"fr", "", ""},
	} {
		got, ok := httpstatuses.Get(test.locale, test.key)
		if got != test.want || ok != (test.want != "") {
			t.Errorf("Get(%q, %q) = %q, %t, want %q", test.locale, test.key, got, ok, test.want)
		}
	}
	for _, status := range []int{-1, 999} {
		if got, ok := httpstatuses.Code("fr", status); got != "" || ok {
			t.Errorf("Code(fr, %d) = %q, %t", status, got, ok)
		}
		if got := httpstatuses.CodeOrUnknown("fr", status); got != "Erreur inconnue" {
			t.Errorf("CodeOrUnknown(fr, %d) = %q", status, got)
		}
	}
	if got := httpstatuses.CodeOrUnknown("", 404); got != "Not Found" {
		t.Errorf("CodeOrUnknown with English fallback = %q", got)
	}
	if got := httpstatuses.CodeOrUnknown("missing", 999); got != "Unknown Error" {
		t.Errorf("CodeOrUnknown with unknown locale = %q", got)
	}
	if got, ok := httpstatuses.Message("fr", "not found"); got != "" || ok {
		t.Errorf("Message with a noncanonical phrase = %q, %t", got, ok)
	}
	if got, ok := httpstatuses.Message("missing", "Not Found"); got != "Not Found" || !ok {
		t.Errorf("Message with unknown locale = %q, %t", got, ok)
	}
}

func TestStatusLists(t *testing.T) {
	locales, keys, messages := httpstatuses.Locales(), httpstatuses.Keys(), httpstatuses.MessageKeys()
	if len(locales) != 129 || !slices.IsSorted(locales) || !httpstatuses.HasLocale("pt_BR") ||
		httpstatuses.HasLocale("pt-br") || httpstatuses.HasLocale("") {
		t.Fatalf("unexpected locales: %v", locales)
	}
	if len(keys) != 78 || !slices.IsSorted(keys) || keys[0] != "0" || keys[1] != "100" || keys[76] != "599" || keys[77] != "unknownError" {
		t.Fatalf("unexpected status keys: %v", keys)
	}
	if len(messages) != 76 || !slices.IsSorted(messages) || messages[0] != "A Timeout Occurred" || messages[75] != "Web Server is Down" {
		t.Fatalf("unexpected message keys: %v", messages)
	}
	for _, locale := range locales {
		if !httpstatuses.HasLocale(locale) {
			t.Errorf("HasLocale(%q) = false", locale)
		}
		all, phrases := httpstatuses.All(locale), httpstatuses.Messages(locale)
		if len(all) != len(keys) || len(phrases) != len(messages) {
			t.Fatalf("unexpected list lengths for %s", locale)
		}
		for i, entry := range all {
			got, ok := httpstatuses.Get(locale, entry.Key)
			if !ok || got == "" || got != entry.Value || entry.Key != keys[i] {
				t.Errorf("All(%q)[%d] = %+v, lookup gave %q, %t", locale, i, entry, got, ok)
			}
			if code, err := strconv.Atoi(entry.Key); err == nil {
				if byCode, ok := httpstatuses.Code(locale, code); !ok || byCode != got {
					t.Errorf("Code(%q, %d) = %q, %t, want %q", locale, code, byCode, ok, got)
				}
			}
		}
		for i, entry := range phrases {
			got, ok := httpstatuses.Message(locale, entry.Key)
			if !ok || got == "" || got != entry.Value || entry.Key != messages[i] {
				t.Errorf("Messages(%q)[%d] = %+v, lookup gave %q, %t", locale, i, entry, got, ok)
			}
		}
	}
	if !slices.Equal(httpstatuses.All(""), httpstatuses.All("en")) ||
		!slices.Equal(httpstatuses.Messages("missing"), httpstatuses.Messages("en")) {
		t.Error("expected English lists for empty and unknown locales")
	}
}

func TestStatusListsAreCopies(t *testing.T) {
	for _, list := range []func() []string{httpstatuses.Locales, httpstatuses.Keys, httpstatuses.MessageKeys} {
		a := list()
		first := a[0]
		a[0] = ""
		if list()[0] != first {
			t.Errorf("modifying a list changed %q in the bundle", first)
		}
	}
	for _, list := range []func(string) []httpstatuses.Entry{httpstatuses.All, httpstatuses.Messages} {
		a := list("fr")
		first := a[0]
		a[0] = httpstatuses.Entry{}
		if list("fr")[0] != first {
			t.Errorf("modifying a list changed %+v in the bundle", first)
		}
	}
}
