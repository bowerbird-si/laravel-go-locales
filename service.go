package locales

import (
	"context"
	"slices"

	"github.com/bowerbird-si/laravel-go-locales/internal/phpcmp"
)

// Application is what the service needs to know about the application it runs in. PHP:
// app()->getLocale(), app()->getFallbackLocale(), lang_path() and base_path().
type Application struct {
	// Locale is the application's locale, as it is configured: not necessarily a canonical code.
	// PHP: app.locale.
	Locale string
	// FallbackLocale is the application's fallback locale, empty when PHP's app.fallback_locale
	// is null. PHP: app.fallback_locale.
	FallbackLocale string
	// LangPath is the directory of the application's translations. PHP: lang_path(). Empty means
	// that there are none: no directory is read.
	LangPath string
	// ProjectRoot is the directory the language directory and its entries may lead to. One that
	// leads out of it, a link included, is left out, and a language directory that leads out of it
	// gives no installed locale: PHP throws a SourcePathException for either. Empty means the
	// language directory itself, so that an application can keep its translations anywhere. PHP:
	// base_path().
	ProjectRoot string
}

// Service is the locale service: which locales exist, which are installed, which are protected,
// and how to name them. PHP: LaravelLang\Locales\Services\MainService, behind the Locales facade.
//
// Every method takes the context of the request, job or command it answers for, and reads the
// application when it is called: [Service.Set] has put the locale of that context on it, and the
// installed locales are read from the language directory again. A Service changes nothing after
// [New], so many goroutines can share one.
type Service struct {
	readLocale  func(context.Context) string
	writeLocale func(context.Context, string) context.Context
	app         Application
	aliases     Aliases
	index       *aliasIndex
	names       *LocaleNames
}

// New returns the service of an application with its aliases. PHP: the container builds MainService
// on config('localization_main.aliases').
func New(app Application, aliases Aliases) *Service {
	index := newIndex(aliases)
	return &Service{
		app:     app,
		aliases: slices.Clone(aliases),
		index:   index,
		names:   &LocaleNames{index: index},
	}
}

// WithLanguage returns a copy using the application's context language, like
// PHP's app()->getLocale() and app()->setLocale(). For example, pass lang.Locale
// and lang.WithLocale when all callers have Laravel application contexts.
func (s *Service) WithLanguage(read func(context.Context) string, write func(context.Context, string) context.Context) *Service {
	copy := *s
	if read != nil && write != nil {
		copy.readLocale, copy.writeLocale = read, write
	}
	return &copy
}

// Application returns the application the service reads.
func (s *Service) Application() Application {
	return s.app
}

// Aliases returns the application's aliases as they were given. PHP: config('localization_main.aliases').
func (s *Service) Aliases() Aliases {
	return slices.Clone(s.aliases)
}

// Names returns the lookups on the service's aliases. PHP: the LocaleNames service of the container.
func (s *Service) Names() *LocaleNames {
	return s.names
}

// Available returns every locale the project publishes, by code or by alias, sorted. PHP:
// Locales::available($aliased = true).
func (s *Service) Available(ctx context.Context, aliased bool) []string {
	return s.formatSorted(localeValues[:], aliased)
}

// Installed returns the locales whose translations are in the language directory, and the
// protected ones, by code or by alias, sorted. PHP: Locales::installed($aliased = true).
//
// An entry directly in the directory counts by its name without its last extension, and a *.json
// file one level below vendor by its name. A name that is neither a canonical code nor the alias
// of one is left out, and so is one that starts with a dot. The vendor directory and an entry
// that lead out of the project root, a link included, are left out too: PHP throws a
// SourcePathException for either.
func (s *Service) Installed(ctx context.Context, aliased bool) []string {
	installed := s.installedList(ctx, aliased)
	phpcmp.Sort(installed)
	return installed
}

// Uninstalled returns every locale that isn't installed, by code or by alias, sorted. PHP:
// Locales::uninstalled($aliased = true).
func (s *Service) Uninstalled(ctx context.Context, aliased bool) []string {
	installed := s.installedList(ctx, false)
	codes := make([]Locale, 0, len(localeValues))
	for _, locale := range localeValues {
		if !slices.Contains(installed, string(locale)) {
			codes = append(codes, locale)
		}
	}
	return s.formatSorted(codes, aliased)
}

// Protects returns the current locale and the fallback locale, once each, in that order. PHP:
// Locales::protects($aliased = true).
func (s *Service) Protects(ctx context.Context, aliased bool) []string {
	return phpcmp.Unique([]string{s.Current(ctx, aliased), s.Fallback(ctx, aliased)})
}

// Current returns the application's locale when the project publishes it, and the fallback locale
// otherwise. PHP: Locales::current($aliased = true).
func (s *Service) Current(ctx context.Context, aliased bool) string {
	locale := s.localeOf(ctx)
	if s.publishes(locale) {
		return s.format(locale, aliased)
	}
	return s.Fallback(ctx, aliased)
}

// Fallback returns the application's fallback locale when the project publishes it, and en
// otherwise. PHP: Locales::fallback($aliased = true).
func (s *Service) Fallback(ctx context.Context, aliased bool) string {
	if locale := s.app.FallbackLocale; s.publishes(locale) {
		return s.format(locale, aliased)
	}
	if aliased {
		return s.format(English.String(), true)
	}
	return English.String()
}

// IsAvailable says whether the project publishes the locale. PHP: Locales::isAvailable($locale).
// nil, an empty code and "0" are no locales.
func (s *Service) IsAvailable(ctx context.Context, locale Arg) bool {
	code, ok := s.index.canonical(locale)
	return ok && isLocale(code)
}

// IsInstalled says whether the locale's translations are in the language directory, or it is
// protected. PHP: Locales::isInstalled($locale).
//
// The code is looked up in the installed list as PHP's Collection::contains() looks it up,
// loosely: with the aliases `'01' => 'fr'` and `'de' => '01'`, the list holds "01", and "1" and
// "1.0" are in it. The language directory is read only for a code the list can hold, so a
// request that asks for any other string costs no reading of the directory.
func (s *Service) IsInstalled(ctx context.Context, locale Arg) bool {
	code, ok := s.index.canonical(locale)
	if !ok || !s.installable(ctx, code) {
		return false
	}
	for _, installed := range s.installedList(ctx, false) {
		if phpcmp.Equal(installed, code) {
			return true
		}
	}
	return false
}

// installable says whether the installed list can hold code. A value the language directory
// adds is published, so it is a canonical code or a code an alias is configured for; the other
// values are the current locale and the fallback locale, which are of the same kinds. PHP
// compares two numeric strings as numbers, so a numeral is looked up only where a configured
// code or an alias is one.
func (s *Service) installable(ctx context.Context, code string) bool {
	if s.publishes(code) {
		return true
	}
	current, fallback := s.Current(ctx, false), s.Fallback(ctx, false)
	return code == current || code == fallback || phpcmp.Numeral(code) && s.index.numerals
}

// IsProtected says whether the locale is the current one or the fallback one. PHP:
// Locales::isProtected($locale), whose Collection::contains() compares loosely. By code, the
// current locale and the fallback locale are canonical codes, which are never numerals, so PHP's
// loose comparison and this one agree.
func (s *Service) IsProtected(ctx context.Context, locale Arg) bool {
	code, ok := s.index.canonical(locale)
	return ok && (code == s.Current(ctx, false) || code == s.Fallback(ctx, false))
}

// Info returns the locale with its names, named in the current locale. PHP:
// Locales::info($locale = null).
//
// nil is the current locale. An empty code, "0" and a locale the project doesn't publish are an
// error that matches [ErrUnknownLocale]. The code of a LocaleData is taken as it is, and an alias
// is resolved to its code, as PHP's fromAlias() does.
func (s *Service) Info(ctx context.Context, locale Arg) (LocaleData, error) {
	switch kindOf(locale) {
	case nullKind:
		locale = s.Current(ctx, false)
	case invalidKind:
		return LocaleData{}, invalidArgument(locale)
	}
	code, ok := s.index.canonical(locale)
	switch {
	case ok && !s.publishes(code):
		// PHP checks the code it resolved to, and names that one: an alias of a code the project
		// doesn't publish makes the two differ.
		return LocaleData{}, &UnknownLocaleError{Locale: code}
	case !ok:
		return LocaleData{}, &UnknownLocaleError{Locale: named(locale)}
	}
	// PHP names the locale in the current locale as the application uses it, alias included. The
	// code is resolved once more, as one() does for a LocaleData whose code is an alias.
	return s.names.One(s.Current(ctx, true), code)
}

// LocaleChange is what [Service.Set] changed. PHP: the fields of the LocaleUpdated event.
type LocaleChange struct {
	// Locale is the locale that was set: a canonical code.
	Locale string
	// Previous is the application's locale before, as it was configured or set.
	Previous string
}

// Set makes a locale the application's for the rest of ctx, when the locale is installed, and
// says what changed. PHP: Locales::set($locale).
//
// The locale is set by its canonical code, also when it already was the application's. The
// context to pass on comes back, with nil when nothing happened, for a locale that isn't
// installed. What follows the change, such as an event, is up to the caller.
func (s *Service) Set(ctx context.Context, locale Arg) (context.Context, *LocaleChange) {
	code, ok := s.index.canonical(locale)
	// PHP checks the locale as it was passed, where an alias can name another alias.
	if !ok || !s.IsInstalled(ctx, locale) {
		return ctx, nil
	}
	change := &LocaleChange{Locale: code, Previous: s.localeOf(ctx)}
	if s.writeLocale != nil {
		return s.writeLocale(ctx, code), change
	}
	return context.WithValue(ctx, localeKey{s}, code), change
}

// FromAlias returns the canonical code of a locale, and false for an empty code. PHP:
// Locales::fromAlias($locale = null). nil is the current locale. A string that is no alias comes
// back as it is.
func (s *Service) FromAlias(ctx context.Context, locale Arg) (string, bool) {
	if kindOf(locale) == nullKind {
		locale = s.Current(ctx, true)
	}
	return s.index.canonical(locale)
}

// ToAlias returns the alias of a locale, and false for an empty code. PHP:
// Locales::toAlias($locale = null). nil is the current locale. A string that is no canonical code
// comes back as it is.
func (s *Service) ToAlias(ctx context.Context, locale Arg) (string, bool) {
	if kindOf(locale) == nullKind {
		locale = s.Current(ctx, true)
	}
	return s.index.alias(locale)
}

// Data returns the lists of the service as locales with their names. PHP: Locales::data(), which
// gives a DataService.
func (s *Service) Data() Data {
	return Data{service: s}
}

// Data is the lists of a [Service] as locales with their names. PHP:
// LaravelLang\Locales\Services\DataService.
//
// Every locale is named in the current locale, by its canonical code. The lists fail only where
// PHP's throw: see [LocaleNames.One].
type Data struct {
	service *Service
}

// Available returns every locale the project publishes, named in the current locale. PHP:
// DataService::available().
func (d Data) Available(ctx context.Context) ([]LocaleData, error) {
	return d.each(ctx, d.service.Available(ctx, false))
}

// Current returns the current locale with its names, named in the current locale. PHP:
// DataService::current().
func (d Data) Current(ctx context.Context) (LocaleData, error) {
	return d.one(ctx, d.service.Current(ctx, false))
}

// Fallback returns the fallback locale with its names, named in the current locale. PHP:
// DataService::fallback().
func (d Data) Fallback(ctx context.Context) (LocaleData, error) {
	return d.one(ctx, d.service.Fallback(ctx, false))
}

// Installed returns the installed locales, named in the current locale. PHP:
// DataService::installed().
func (d Data) Installed(ctx context.Context) ([]LocaleData, error) {
	return d.each(ctx, d.service.Installed(ctx, false))
}

// Protects returns the protected locales, named in the current locale. PHP:
// DataService::protects().
func (d Data) Protects(ctx context.Context) ([]LocaleData, error) {
	return d.each(ctx, d.service.Protects(ctx, false))
}

// Uninstalled returns the locales that aren't installed, named in the current locale. PHP:
// DataService::uninstalled().
func (d Data) Uninstalled(ctx context.Context) ([]LocaleData, error) {
	return d.each(ctx, d.service.Uninstalled(ctx, false))
}

// each names every code of a list as DataService::map() does.
func (d Data) each(ctx context.Context, codes []string) ([]LocaleData, error) {
	list := make([]LocaleData, len(codes))
	for i, code := range codes {
		var err error
		if list[i], err = d.one(ctx, code); err != nil {
			return nil, err
		}
	}
	return list, nil
}

// one names a code in the current locale. PHP: DataService::map(), which is LocaleNames::one()
// on the current locale's canonical code.
func (d Data) one(ctx context.Context, code string) (LocaleData, error) {
	return d.service.names.One(d.service.Current(ctx, false), code)
}

// localeKey is where one service puts a context's locale. The key is private to this package
// and holds the service, so nothing else reads or writes the locale, and a context that one
// service's Set returned still reads the configured locale on another service: each application
// has a service of its own.
type localeKey struct {
	service *Service
}

// localeOf is the application's locale for ctx: the one Set put on it, or the configured one.
func (s *Service) localeOf(ctx context.Context) string {
	if s.readLocale != nil {
		return s.readLocale(ctx)
	}
	if locale, ok := ctx.Value(localeKey{s}).(string); ok {
		return locale
	}
	return s.app.Locale
}

// installedList is PHP's installed() before it sorts: the locales the language directory installs,
// in the order glob() reads them, and then the protected ones, once each. A value that comes
// twice is kept the first time, which leaves the result of PHP's unique() the same at a cost that
// doesn't grow with the size of the directory.
func (s *Service) installedList(ctx context.Context, aliased bool) []string {
	var installed []string
	seen := make(map[string]struct{})
	add := func(value string) {
		if _, ok := seen[value]; !ok {
			seen[value] = struct{}{}
			installed = append(installed, value)
		}
	}
	for _, name := range s.discovered() {
		if value := s.format(name, aliased); s.publishes(value) {
			add(value)
		}
	}
	add(s.Current(ctx, aliased))
	add(s.Fallback(ctx, aliased))
	return phpcmp.Unique(installed)
}

// formatSorted sorts locales by code, or by the alias the application uses for each. PHP:
// available() and uninstalled() map the codes through formatLocale() only for aliases; by code
// they are the canonical codes as they are, whatever an alias of another locale names.
func (s *Service) formatSorted(locales []Locale, aliased bool) []string {
	values := make([]string, len(locales))
	for i, locale := range locales {
		values[i] = locale.String()
		if aliased {
			values[i] = s.format(values[i], true)
		}
	}
	phpcmp.Sort(values)
	return values
}

// format is a locale by code or by alias. PHP: MainService::formatLocale(), where a string that
// is neither stays as it is.
func (s *Service) format(locale string, aliased bool) string {
	value, ok := s.index.canonical(locale)
	if aliased {
		value, ok = s.index.alias(locale)
	}
	if !ok {
		return locale
	}
	return value
}

// publishes says whether the project publishes a code or an alias.
func (s *Service) publishes(locale string) bool {
	code, ok := s.index.canonical(locale)
	return ok && isLocale(code)
}

// isLocale says whether a code is one of the canonical codes.
func isLocale(code string) bool {
	_, ok := LocaleOf(code)
	return ok
}
