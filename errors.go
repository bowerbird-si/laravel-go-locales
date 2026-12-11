package locales

import "errors"

// ErrUnknownLocale is the error for a locale the Laravel-Lang project doesn't publish, and for
// a display locale without names. Test for it with errors.Is. PHP:
// LaravelLang\Exceptions\UnknownLocaleException.
var ErrUnknownLocale = errors.New("unknown locale")

// ErrInvalidArgument is the error for a locale passed as a value of a type the lookups don't
// take, which [AcceptsInput] reports. PHP's methods throw a TypeError for it.
var ErrInvalidArgument = errors.New("invalid argument")

// UnknownLocaleError says which locale was unknown, in the words of PHP's exception.
type UnknownLocaleError struct {
	// Locale is the locale as it was passed, or "null" for nil.
	Locale string
}

// Error returns PHP's message, `Unknown locale: qwerty`.
func (e *UnknownLocaleError) Error() string {
	return "Unknown locale: " + e.Locale
}

// Unwrap makes the error match [ErrUnknownLocale].
func (e *UnknownLocaleError) Unwrap() error {
	return ErrUnknownLocale
}
