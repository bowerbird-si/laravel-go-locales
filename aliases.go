package locales

import "github.com/bowerbird-si/laravel-go-locales/internal/phpcmp"

// Alias gives a canonical code the name the application uses for it.
type Alias struct {
	// Canonical is the canonical code, such as de_CH.
	Canonical string
	// Alias is the name the application uses for it, such as de-CH.
	Alias string
}

// Aliases are an application's locale aliases. PHP: config('localization_main.aliases').
//
// The order matters where two codes share one alias, as it does in a PHP array: the pair given
// later wins the alias, and a pair for a code that already has one replaces the alias without
// moving the code. Matching is case-sensitive.
//
//	locales.Aliases{{Canonical: "de_CH", Alias: "de-CH"}}
type Aliases []Alias

// aliasIndex holds the two ways through a list of aliases that PHP builds on every lookup: from
// a canonical code to its alias, and from an alias to the code it names.
type aliasIndex struct {
	aliases map[string]string // canonical code as configured -> alias
	codes   map[string]string // alias -> the last code in Aliases that has it
	// numerals says whether a configured code or alias is a numeral, which PHP compares with
	// another numeral as a number.
	numerals bool
}

// newIndex indexes a list of aliases as PHP reads one: items() gives code -> alias, and
// items()->flip() gives alias -> code with the last code that has an alias winning it.
func newIndex(aliases Aliases) *aliasIndex {
	index := &aliasIndex{
		aliases: make(map[string]string, len(aliases)),
		codes:   make(map[string]string, len(aliases)),
	}
	// The codes in the order they were first given an alias, as a PHP array keeps its keys.
	var order []string
	for _, pair := range aliases {
		index.numerals = index.numerals || phpcmp.Numeral(pair.Alias)
		if _, seen := index.aliases[pair.Canonical]; !seen {
			index.numerals = index.numerals || phpcmp.Numeral(pair.Canonical)
			order = append(order, pair.Canonical)
		}
		index.aliases[pair.Canonical] = pair.Alias
	}
	for _, code := range order {
		index.codes[index.aliases[code]] = code
	}
	return index
}

// canonical is the code a locale stands for. PHP: AliasLangConfig::from($value).
//
// The code of a LocaleData is taken as it is. For a string the result is false, PHP's null, when
// it is empty or "0"; an alias gives the code it names, and any other string is its own code.
// nil and a value of another type are null.
func (x *aliasIndex) canonical(arg Arg) (string, bool) {
	code, _, kind := parts(arg)
	switch kind {
	case dataKind:
		return code, true
	case codeKind:
	default:
		return "", false
	}
	if code == "" || code == "0" {
		return "", false
	}
	if canonical, ok := x.codes[code]; ok {
		return canonical, true
	}
	return code, true
}

// alias is the name the application uses for a locale. PHP: AliasLangConfig::to($value).
//
// The alias of a LocaleData is taken as it is. For a string the result is false, PHP's null, when
// it is empty or "0"; a canonical code that has an alias gives it, and any other string is its
// own alias. nil and a value of another type are null.
func (x *aliasIndex) alias(arg Arg) (string, bool) {
	code, alias, kind := parts(arg)
	switch kind {
	case dataKind:
		return alias, true
	case codeKind:
	default:
		return "", false
	}
	if code == "" || code == "0" {
		return "", false
	}
	if configured, ok := x.aliases[code]; ok {
		return configured, true
	}
	return code, true
}
