package attributes_test

import (
	"slices"
	"testing"

	"github.com/bowerbird-si/laravel-go-locales/attributes"
)

func TestAttributeLookups(t *testing.T) {
	for _, test := range []struct {
		locale, key, want string
	}{
		{"fr", "email", "e-mail"},
		{"fr", "affiliate_url", "URL d'affiliation"},
		{"nl", "email", "e-mailadres"},
		{"pt_BR", "first_name", "primeiro nome"},
		{"", "first_name", "first name"},
		{"missing", "first_name", "first name"},
		{"FR", "first_name", "first name"},
		{"fr", "Email", ""},
		{"fr", "", ""},
	} {
		got, ok := attributes.Get(test.locale, test.key)
		if got != test.want || ok != (test.want != "") {
			t.Errorf("Get(%q, %q) = %q, %t, want %q", test.locale, test.key, got, ok, test.want)
		}
	}
}

func TestAttributeLists(t *testing.T) {
	locales, keys := attributes.Locales(), attributes.Keys()
	if len(locales) != 129 || !slices.IsSorted(locales) || !attributes.HasLocale("pt_BR") ||
		attributes.HasLocale("pt-br") || attributes.HasLocale("") {
		t.Fatalf("unexpected locales: %v", locales)
	}
	if len(keys) != 127 || keys[0] != "address" || keys[1] != "affiliate_url" || keys[126] != "year" {
		t.Fatalf("unexpected attribute keys: %v", keys)
	}
	for _, locale := range locales {
		if !attributes.HasLocale(locale) {
			t.Errorf("HasLocale(%q) = false", locale)
		}
		all := attributes.All(locale)
		if len(all) != len(keys) {
			t.Fatalf("All(%q) has %d entries, want %d", locale, len(all), len(keys))
		}
		for i, entry := range all {
			got, ok := attributes.Get(locale, entry.Key)
			if !ok || got == "" || got != entry.Value || entry.Key != keys[i] {
				t.Errorf("All(%q)[%d] = %+v, lookup gave %q, %t", locale, i, entry, got, ok)
			}
		}
	}
	for _, locale := range []string{"", "missing"} {
		if !slices.Equal(attributes.All(locale), attributes.All("en")) {
			t.Errorf("All(%q) differs from All(en)", locale)
		}
	}
}

func TestAttributeListsAreCopies(t *testing.T) {
	for _, list := range []func() []string{attributes.Locales, attributes.Keys} {
		a := list()
		first := a[0]
		a[0] = ""
		if list()[0] != first {
			t.Errorf("modifying a list changed %q in the bundle", first)
		}
	}
	a := attributes.All("fr")
	first := a[0]
	a[0] = attributes.Entry{}
	if attributes.All("fr")[0] != first {
		t.Errorf("modifying a list changed %+v in the bundle", first)
	}
}
