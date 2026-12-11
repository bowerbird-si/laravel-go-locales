package laravellocales

import (
	"context"

	"github.com/bowerbird-si/laravel-go-locales"
)

// Each helper is one call of PHP's `Locales` facade. It reads the service from ctx, so pass the
// request, or the ctx that a handler, job, listener or command received. Like laravel.ServicesOf,
// the helpers panic when ctx doesn't carry the application.

// Available returns every locale the project publishes, by code or by alias, sorted. PHP:
// Locales::available($aliased = true).
func Available(ctx context.Context, aliased bool) []string {
	return From(ctx).Available(ctx, aliased)
}

// Installed returns the locales whose translations are in the language directory, and the
// protected ones, by code or by alias, sorted. PHP: Locales::installed($aliased = true).
func Installed(ctx context.Context, aliased bool) []string {
	return From(ctx).Installed(ctx, aliased)
}

// Uninstalled returns every locale that isn't installed, by code or by alias, sorted. PHP:
// Locales::uninstalled($aliased = true).
func Uninstalled(ctx context.Context, aliased bool) []string {
	return From(ctx).Uninstalled(ctx, aliased)
}

// Protects returns the current locale and the fallback locale, once each, in that order. PHP:
// Locales::protects($aliased = true).
func Protects(ctx context.Context, aliased bool) []string {
	return From(ctx).Protects(ctx, aliased)
}

// Current returns the application's locale when the project publishes it, and the fallback locale
// otherwise. PHP: Locales::current($aliased = true).
func Current(ctx context.Context, aliased bool) string {
	return From(ctx).Current(ctx, aliased)
}

// Fallback returns the application's fallback locale when the project publishes it, and en
// otherwise. PHP: Locales::fallback($aliased = true).
func Fallback(ctx context.Context, aliased bool) string {
	return From(ctx).Fallback(ctx, aliased)
}

// IsAvailable says whether the project publishes the locale. PHP: Locales::isAvailable($locale).
// nil, an empty code and "0" are no locales.
func IsAvailable(ctx context.Context, locale locales.Arg) bool {
	return From(ctx).IsAvailable(ctx, locale)
}

// IsInstalled says whether the locale's translations are in the language directory, or it is
// protected. PHP: Locales::isInstalled($locale).
func IsInstalled(ctx context.Context, locale locales.Arg) bool {
	return From(ctx).IsInstalled(ctx, locale)
}

// IsProtected says whether the locale is the current one or the fallback one. PHP:
// Locales::isProtected($locale).
func IsProtected(ctx context.Context, locale locales.Arg) bool {
	return From(ctx).IsProtected(ctx, locale)
}

// Info returns the locale with its names, named in the current locale. PHP:
// Locales::info($locale = null). nil is the current locale. An empty code, "0" and a locale the
// project doesn't publish are an error that matches [locales.ErrUnknownLocale].
func Info(ctx context.Context, locale locales.Arg) (locales.LocaleData, error) {
	return From(ctx).Info(ctx, locale)
}

// FromAlias returns the canonical code of a locale, and false for an empty code. PHP:
// Locales::fromAlias($locale = null). nil is the current locale. A string that is no alias comes
// back as it is.
func FromAlias(ctx context.Context, locale locales.Arg) (string, bool) {
	return From(ctx).FromAlias(ctx, locale)
}

// ToAlias returns the alias of a locale, and false for an empty code. PHP:
// Locales::toAlias($locale = null). nil is the current locale. A string that is no canonical code
// comes back as it is.
func ToAlias(ctx context.Context, locale locales.Arg) (string, bool) {
	return From(ctx).ToAlias(ctx, locale)
}

// Data returns the lists of the service as locales with their names, each named in the current
// locale. PHP: Locales::data(), which gives a DataService.
func Data(ctx context.Context) locales.Data {
	return From(ctx).Data()
}
