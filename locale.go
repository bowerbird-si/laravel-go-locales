package locales

// Locale is a locale of the Laravel-Lang project, by its canonical code.
//
// PHP: LaravelLang\LocaleList\Locale, an enum with one case per locale. Each constant carries the
// name of PHP's case, so [French] is Locale::French and its code is "fr". A code that isn't one
// of the 129 is never a Locale: [LocaleOf] says so where PHP's Locale::tryFrom() gives null.
type Locale string

// String returns the canonical code. PHP: Locale::French->value.
func (l Locale) String() string {
	return string(l)
}

// Name returns the name of the case, as PHP declares it. PHP: Locale::French->name. It is empty
// for a string that is no locale.
func (l Locale) Name() string {
	return localeNames[l]
}

// Values returns every locale, in the order PHP declares the cases. PHP: Locale::values() and
// Locale::cases(), which differ only in their type.
func Values() []Locale {
	values := make([]Locale, len(localeValues))
	copy(values, localeValues[:])
	return values
}

// LocaleOf returns the locale of a canonical code, and false for any other string. PHP:
// Locale::tryFrom(), which is case-sensitive: "FR" and "fr_FR" are no locales.
func LocaleOf(code string) (Locale, bool) {
	_, ok := localeNames[Locale(code)]
	return Locale(code), ok
}

// ParseLocale returns the locale of a canonical code, and an error that matches [ErrUnknownLocale]
// for any other string. PHP: Locale::from(), which throws a ValueError.
func ParseLocale(code string) (Locale, error) {
	if locale, ok := LocaleOf(code); ok {
		return locale, nil
	}
	return "", &UnknownLocaleError{Locale: code}
}

// localeArg is the argument of a lookup: a code that is its own alias.
func (l Locale) localeArg() (code, alias string, data bool) {
	return string(l), string(l), false
}

// Direction is the writing direction of a locale. PHP: LaravelLang\LocaleList\Direction.
type Direction string

const (
	// DirectionLeftToRight writes from left to right, "ltr". PHP: Direction::LeftToRight.
	DirectionLeftToRight Direction = "ltr"
	// DirectionRightToLeft writes from right to left, "rtl". PHP: Direction::RightToLeft.
	DirectionRightToLeft Direction = "rtl"
)

// String returns the direction's value. PHP: Direction::LeftToRight->value.
func (d Direction) String() string {
	return string(d)
}

// Name returns the name of the case, as PHP declares it. PHP: Direction::LeftToRight->name. It is
// empty for a string that is no direction.
func (d Direction) Name() string {
	switch d {
	case DirectionLeftToRight:
		return "LeftToRight"
	case DirectionRightToLeft:
		return "RightToLeft"
	}
	return ""
}

// Directions returns both directions, in the order PHP declares the cases. PHP: Direction::cases().
func Directions() []Direction {
	return []Direction{DirectionLeftToRight, DirectionRightToLeft}
}

// DirectionOf returns the direction of a value, and false for any other string. PHP:
// Direction::tryFrom().
func DirectionOf(value string) (Direction, bool) {
	switch value {
	case string(DirectionLeftToRight), string(DirectionRightToLeft):
		return Direction(value), true
	}
	return "", false
}
