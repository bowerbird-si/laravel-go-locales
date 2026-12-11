package locales

// SortBy says how [NativeNames] orders its list. PHP: LaravelLang\NativeLocaleNames\Enums\SortBy.
type SortBy int

const (
	// SortByNone keeps the order of the data, which is alphabetical by code. PHP: SortBy::None.
	// It is the zero value.
	SortByNone SortBy = iota
	// SortByKey orders by code. PHP: SortBy::Key.
	SortByKey
	// SortByValue orders by name, and equal names keep the order of the data. PHP: SortBy::Value.
	SortByValue
)

// LocaleName is the name of one locale in one display locale.
type LocaleName struct {
	// Code is the canonical code of the locale that is named.
	Code string `json:"code"`
	// Name is its name in the display locale.
	Name string `json:"name"`
}

// NativeDisplay is the display locale whose names are the native ones, each locale named in its
// own language. PHP: LocaleNames::$default.
const NativeDisplay = "_native"

// NativeNames returns the name of every locale, as the display locale writes them. PHP:
// LocaleNames::get($locale, $sortBy).
//
// An empty display locale, "0" and a locale without names give the native names, as PHP falls
// back to its default file. The names are a fresh list that the caller may change.
func NativeNames(display string, sort SortBy) []LocaleName {
	return NativeNamesWithDefault(NativeDisplay, display, sort)
}

// NativeNamesWithDefault is [NativeNames] with another default than the native names: what an
// empty, unknown or "0" display locale gives. PHP: LocaleNames::get() after LocaleNames::$default
// was changed. A default without names gives an empty list, where PHP throws a TypeError.
func NativeNamesWithDefault(defaultDisplay, display string, sort SortBy) []LocaleName {
	t := tables()
	file, ok := t.file(display)
	if !ok || display == "" || display == "0" {
		if file, ok = t.file(defaultDisplay); !ok {
			return nil
		}
	}
	switch sort {
	case SortByKey:
		return file.list(t.byKey)
	case SortByValue:
		return file.list(file.ascending())
	}
	return file.list(nil)
}
