# 0002: The locale of a context

Date: 2026-12-11.

## Context

PHP's `MainService` reads the application from the container: `app()->getLocale()`,
`app()->getFallbackLocale()`, `lang_path()` and `app()->setLocale()`. Laravel for Go 0.2 has no
application locale, no fallback locale and no translator. PHP sets the locale for the whole
process, which is one request; a Go server answers many requests at once, so one value for the
process would leak one request's locale into the others.

## Decision

The root package takes what it needs to know about the application as a value, `Application`: the
configured locale, the fallback locale, the language directory and the project root. The locale
that `Set` sets lives on the `context.Context` every method of the service takes first, under a key
that is private to the package and holds the service itself, so that a context one service's `Set`
returned still reads the configured locale on another. `Set` returns the context to pass on, as the
framework's own `log.With` does, and reports what changed; it dispatches nothing.

The adapter builds the `Application` from its `Config`, whose locale and fallback come from
`APP_LOCALE` and `APP_FALLBACK_LOCALE`, and dispatches `LocaleUpdated` through the framework's
event dispatcher with the context `Set` returned.

## Consequences

- The core is tested without the framework, against the same fixtures as the adapter.
- A locale set on a context lasts for that context and the contexts derived from it. Code that
  receives the context, a listener for one, reads the new locale; the next request starts with
  `APP_LOCALE`.
- There is no lock and no shared state: a `Service` is safe for any number of goroutines.
- When the framework ships an application locale, the adapter's `Application` can read it from
  the context instead of the configuration, and the root package stays as it is.

## Note (2026-12-28)

Laravel for Go v0.5.0 added `config.App.Locale`, `config.App.FallbackLocale`, and
`go.laravel.com/lang`. In `laravel-go-locales` v0.5.0 (requiring `go.laravel.com` v0.7.0),
`laravellocales` does not read them yet and still reads `APP_LOCALE` and `APP_FALLBACK_LOCALE`
into its own `Application` and context state.
