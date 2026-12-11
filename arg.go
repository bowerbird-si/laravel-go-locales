package locales

import "fmt"

// Arg is a locale as a lookup takes it: a string, a canonical code or an alias; a [Locale]; the
// data of a locale, a [LocaleData] or a pointer to one; or nil, which is PHP's null and lets each
// method decide what it means.
//
// PHP's methods take `Locale|LocaleData|string|null`. Arg is any, so that a string literal is one
// as it is:
//
//	service.Info(ctx, "fr")
//	service.Info(ctx, locales.French)
//	service.Info(ctx, nil)
//
// [AcceptsInput] says whether a value is one. A value of another type is no locale: a lookup that
// can fail gives an error that matches [ErrInvalidArgument], and the others answer as they do for
// no locale at all.
type Arg = any

// AcceptsInput says whether a value is a locale as the lookups take it: nil, a string, a [Locale]
// or a [LocaleData]. PHP: Locales::acceptsInput(mixed $value).
func AcceptsInput(value Arg) bool {
	return kindOf(value) != invalidKind
}

// Normalize returns the code a locale argument carries: the value of a [Locale], the code of a
// [LocaleData] and a string as it is. ok is false for nil, PHP's null, and for a value of another
// type. PHP: Locales::normalize(mixed $value).
func Normalize(value Arg) (code string, ok bool) {
	code, _, kind := parts(value)
	return code, kind == codeKind || kind == dataKind
}

// argKind says what a locale argument is.
type argKind uint8

const (
	// nullKind is PHP's null.
	nullKind argKind = iota
	// codeKind is a string: a canonical code or an alias.
	codeKind
	// dataKind is the data of a locale.
	dataKind
	// invalidKind is a value of another type, which PHP's methods refuse with a TypeError.
	invalidKind
)

// kindOf says what a locale argument is.
func kindOf(arg Arg) argKind {
	_, _, kind := parts(arg)
	return kind
}

// parts is what a locale argument carries: its code and, for the data of a locale, its alias too.
func parts(arg Arg) (code, alias string, kind argKind) {
	switch arg := arg.(type) {
	case nil:
	case string:
		return arg, arg, codeKind
	case Locale:
		return string(arg), string(arg), codeKind
	case LocaleData:
		return arg.Code, arg.Alias, dataKind
	case *LocaleData:
		if arg != nil {
			return arg.Code, arg.Alias, dataKind
		}
	default:
		return "", "", invalidKind
	}
	return "", "", nullKind
}

// named is a locale argument as PHP's UnknownLocaleException names it: the string, the value of a
// Locale, the code of a LocaleData, and "null" for nil and for a value of another type.
func named(arg Arg) string {
	code, _, kind := parts(arg)
	if kind == codeKind || kind == dataKind {
		return code
	}
	return "null"
}

// invalidArgument is the error for a locale passed as a type the lookups don't take. It names the
// type and not the value.
func invalidArgument(arg Arg) error {
	return fmt.Errorf("%w: a locale is a string, a Locale or a LocaleData, not %T", ErrInvalidArgument, arg)
}
