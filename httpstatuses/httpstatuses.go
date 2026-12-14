package httpstatuses

import (
	"slices"
	"strconv"
)

// DefaultLocale is the English fallback for status messages, as in PHP's
// __('http-statuses.404', locale: 'en').
const DefaultLocale = "en"

// UnknownErrorKey is the PHP http-statuses.php key "unknownError", used by
// CodeOrUnknown when the numeric code has no message.
const UnknownErrorKey = "unknownError"

// Entry is one item of PHP's http-statuses.php or http-statuses.json,
// for example Entry{Key: "404", Value: "Non trouvé"} in French.
type Entry struct {
	Key   string `json:"key"`   // The PHP status key or the English JSON message phrase.
	Value string `json:"value"` // The translated PHP message, such as "Non trouvé" in French.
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

// Keys returns a fresh list of keys from PHP's published http-statuses.php in
// ksort() order ("0", "100", ..., "599", "unknownError").
func Keys() []string {
	t := tables()
	keys := make([]string, len(t.Keys))
	for i, pair := range t.Keys {
		keys[i] = pair[0]
	}
	return keys
}

// MessageKeys returns a fresh list of the English keys from PHP's published
// {locale}.json in ksort() order, including "Not Found".
func MessageKeys() []string {
	return slices.Clone(tables().MessageKeys)
}

// Get looks up a message like PHP's __('http-statuses.404', locale: 'fr'),
// which gives "Non trouvé". An empty or unknown locale uses English, and an
// unknown key gives an empty string and false.
func Get(locale, key string) (string, bool) {
	t := tables()
	i, ok := t.byKey[key]
	if !ok {
		return "", false
	}
	return t.rows(locale)[i], true
}

// Code looks up a numeric status like PHP's __('http-statuses.' . 404),
// in the given locale. Code("fr", 404) gives "Non trouvé". Negative and unknown
// codes give an empty string and false. An empty or unknown locale uses English.
func Code(locale string, status int) (string, bool) {
	if status < 0 {
		return "", false
	}
	return Get(locale, strconv.Itoa(status))
}

// CodeOrUnknown returns the localized message for a numeric code or PHP's
// __('http-statuses.unknownError') when the code is unknown. For example,
// CodeOrUnknown("fr", 999) gives "Erreur inconnue". An empty or unknown locale uses English.
func CodeOrUnknown(locale string, status int) string {
	if value, ok := Code(locale, status); ok {
		return value
	}
	value, _ := Get(locale, UnknownErrorKey)
	return value
}

// Message looks up an English message key like PHP's
// __('Not Found', locale: 'fr'), which gives "Non trouvé". An empty or unknown
// locale uses English, and an unknown phrase gives an empty string and false.
func Message(locale, phrase string) (string, bool) {
	t := tables()
	i, ok := t.byMessage[phrase]
	if !ok {
		return "", false
	}
	return t.rows(locale)[i], true
}

// All returns a fresh list of messages in PHP's published http-statuses.php
// ksort() order. An empty or unknown locale uses English.
func All(locale string) []Entry {
	t := tables()
	rows := t.rows(locale)
	entries := make([]Entry, len(t.Keys))
	for i, pair := range t.Keys {
		entries[i] = Entry{Key: pair[0], Value: rows[t.byMessage[pair[1]]]}
	}
	return entries
}

// Messages returns a fresh list of messages in PHP's published {locale}.json
// ksort() order, beginning with "A Timeout Occurred". An empty or unknown locale uses English.
func Messages(locale string) []Entry {
	t := tables()
	rows := t.rows(locale)
	entries := make([]Entry, len(t.MessageKeys))
	for i, key := range t.MessageKeys {
		entries[i] = Entry{Key: key, Value: rows[i]}
	}
	return entries
}
