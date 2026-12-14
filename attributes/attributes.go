package attributes

import "slices"

// DefaultLocale is the English fallback for label lookups, as in PHP's
// __('validation.attributes.email', locale: 'en').
const DefaultLocale = "en"

// Entry is one item of PHP's validation.attributes array, for example
// Entry{Key: "email", Value: "e-mail"} in French.
type Entry struct {
	Key   string `json:"key"`   // The key in PHP's validation.attributes array, such as "email".
	Value string `json:"value"` // The translated label, such as "e-mail" in French.
}

// Locales returns a fresh, sorted list of canonical codes for which PHP's
// laravel-lang/library supplies dictionaries, including "en" and "pt_BR".
func Locales() []string {
	return slices.Clone(tables().codes)
}

// HasLocale reports whether locale is a canonical code with a PHP
// laravel-lang/library dictionary. For example, "pt_BR" matches and "pt-br" does not.
func HasLocale(locale string) bool {
	_, ok := tables().Locales[locale]
	return ok
}

// Keys returns a fresh list of the keys in PHP's validation.attributes array,
// in source order beginning with "address".
func Keys() []string {
	return slices.Clone(tables().Keys)
}

// Get looks up a label like PHP's __('validation.attributes.email', locale: 'fr'),
// which gives "e-mail". An empty or unknown locale uses English, and an unknown
// key gives an empty string and false.
func Get(locale, key string) (string, bool) {
	t := tables()
	i, ok := t.byKey[key]
	if !ok {
		return "", false
	}
	return t.rows(locale)[i], true
}

// All returns a fresh list of labels in source order, like PHP's
// __('validation.attributes', locale: 'fr'). An empty or unknown locale uses English.
func All(locale string) []Entry {
	t := tables()
	rows := t.rows(locale)
	entries := make([]Entry, len(t.Keys))
	for i, key := range t.Keys {
		entries[i] = Entry{Key: key, Value: rows[i]}
	}
	return entries
}
