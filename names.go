package locales

// SortDirection orders a list of locales by their localized name. PHP: the SortDirection enum of
// Laravel-Lang.
type SortDirection int

const (
	// Unsorted keeps the order of the data, which is alphabetical by code. It is the zero value:
	// PHP's null direction.
	Unsorted SortDirection = iota
	// Ascending orders from A to Z. PHP: SortDirection::Ascending.
	Ascending
	// Descending orders from Z to A. PHP: SortDirection::Descending.
	Descending
)

// LocaleData is a locale with its names. PHP: LaravelLang\LocaleNames\LocaleData.
type LocaleData struct {
	// Code is the canonical code.
	Code string `json:"code"`
	// Alias is the application's alias for the code, or the code when it has none.
	Alias string `json:"alias"`
	// Native is the name of the locale as it writes it itself.
	Native string `json:"native"`
	// Localized is the name of the locale in the display locale.
	Localized string `json:"localized"`
}

// LocaleNames is the lookups of a display locale, with an application's aliases. PHP:
// LaravelLang\LocaleNames\LocaleNames, a service of the container.
//
// It changes nothing after [NewLocaleNames], so many goroutines can share one.
type LocaleNames struct {
	index *aliasIndex
}

// NewLocaleNames returns the lookups on an application's aliases. PHP: the container builds
// LocaleNames on config('localization_main.aliases').
func NewLocaleNames(aliases Aliases) *LocaleNames {
	return &LocaleNames{index: newIndex(aliases)}
}

// One returns one locale, named in a display locale. PHP: LocaleNames::one($forLocale, $locale).
//
// The display locale is nil for the native names, or a canonical code or an alias of one; any
// other is an error that matches [ErrUnknownLocale]. The locale itself is a canonical code, an
// alias, a [Locale] or the data of one. Where PHP reads a row that isn't there and fails on a
// warning, the port gives the same [ErrUnknownLocale].
func (n *LocaleNames) One(display, locale Arg) (LocaleData, error) {
	if kindOf(locale) == invalidKind {
		return LocaleData{}, invalidArgument(locale)
	}
	file, err := n.displayFile(display)
	if err != nil {
		return LocaleData{}, err
	}
	code := n.resolved(locale)
	position, ok := tables().byCode[code]
	if !ok {
		return LocaleData{}, &UnknownLocaleError{Locale: code}
	}
	return n.buildAt(file, position), nil
}

// All returns every locale, named in a display locale, in the order of the data or sorted by
// localized name. PHP: LocaleNames::all($forLocale, $direction). The display locale is nil for
// the native names, or a canonical code or an alias of one. Equal names keep the order of the
// data, as PHP's stable sort leaves them.
func (n *LocaleNames) All(display Arg, direction SortDirection) ([]LocaleData, error) {
	file, err := n.displayFile(display)
	if err != nil {
		return nil, err
	}
	var order []int
	switch direction {
	case Ascending:
		order = file.ascending()
	case Descending:
		order = file.descending()
	}
	all := make([]LocaleData, len(tables().codes))
	for i := range all {
		position := i
		if order != nil {
			position = order[i]
		}
		all[i] = n.buildAt(file, position)
	}
	return all, nil
}

// displayFile is the file of a display locale. PHP: LocaleNames::read(): nil and the native
// display locale are the native names, before any alias is read, and a display locale that is
// neither the native names nor a canonical code or an alias of one is an error before any data
// is read.
func (n *LocaleNames) displayFile(display Arg) (*nameFile, error) {
	code, _, kind := parts(display)
	switch kind {
	case invalidKind:
		return nil, invalidArgument(display)
	case nullKind:
		return tables().native, nil
	case codeKind:
		if code == NativeDisplay {
			return tables().native, nil
		}
	}
	resolved, ok := n.index.canonical(display)
	if !ok || (resolved != NativeDisplay && !isLocale(resolved)) {
		return nil, &UnknownLocaleError{Locale: named(display)}
	}
	file, ok := tables().file(resolved)
	if !ok {
		return nil, &UnknownLocaleError{Locale: named(display)}
	}
	return file, nil
}

// resolved is the code a locale is named under. It is PHP's normalize() in one(), where a null
// answer falls back to the native names: the native display locale stays, an alias gives its
// code, and any other string stays as it is.
func (n *LocaleNames) resolved(locale Arg) string {
	code, _, kind := parts(locale)
	if kind == nullKind || (kind == codeKind && code == NativeDisplay) {
		return NativeDisplay
	}
	if resolved, ok := n.index.canonical(locale); ok {
		return resolved
	}
	return code
}

// buildAt is the locale at a position of the data, with its names. PHP: LocaleNames::map(): the
// alias is the configured one or the code, the native name is the native file's and the
// localized name the display locale's.
func (n *LocaleNames) buildAt(file *nameFile, position int) LocaleData {
	t := tables()
	alias, _ := n.index.alias(t.codes[position])
	return LocaleData{
		Code:      t.codes[position],
		Alias:     alias,
		Native:    t.native.names[position],
		Localized: file.names[position],
	}
}
