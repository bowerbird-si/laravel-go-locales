# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.6.0] - 2026-12-30

### Changed

- **Breaking:** Locale switches now affect Laravel translations in the same request by default.

### Migration from 0.5

Before, changing the translator left the locale service unchanged. After upgrading, use one switch.

Pass the context returned by `laravellocales.Set(ctx, "fr")` to `lang.Get` and `lang.Locale`.
Conversely, `laravellocales.Current(lang.WithLocale(ctx, "fr"), false)` reads French.
The package checks installed languages on a switch. Laravel can select any language.
A different default set in the package keeps the two languages separate. In that case,
use both setters or move the default to the application to share one language.

## [0.5.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).
- Updated the README, guides, doc comments, and decision notes to reflect that Laravel for Go now has `config.App.Locale`, `config.App.FallbackLocale`, and `go.laravel.com/lang` (which `laravellocales` does not read yet).

### Migration from 0.4

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-locales v0.4.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-locales@v0.5.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-locales v0.5.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.4.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.3

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-locales v0.3.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-locales@v0.4.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-locales v0.4.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.3.0] - 2026-12-14

### Added

- `httpstatuses` subpackage (standard library only): localized HTTP status messages from
  `laravel-lang/http-statuses` 20.3.1 and `laravel-lang/library` 20.3.1 across all 129 canonical
  locales, with lookups by status code (`Code`, `CodeOrUnknown`), status key (`Get`), English
  phrase (`Message`), full published tables (`All`, `Messages`) in `ksort()` order and English
  (`en`) fallback.
- `attributes` subpackage (standard library only): localized validation attribute labels from
  `laravel-lang/attributes` 20.3.1 and `laravel-lang/library` 20.3.1 across all 129 canonical
  locales (`Get`, `All`, `Keys`, `Locales`, `HasLocale`) with English (`en`) fallback.
- `laravellocales` helpers bound to the request's current locale: `HTTPStatus`,
  `HTTPStatusOrUnknown`, `HTTPStatusKey`, `HTTPStatusMessage`, `HTTPStatuses`,
  `HTTPStatusMessages`, `Abort`, `Attribute`, `AttributeLabel`, and `Attributes`.

## [0.2.0] - 2026-12-11

Requires go.laravel.com v0.3.0 (was v0.2.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.3.0 (was v0.2.0).

### Migration from 0.1

Update the package and framework requirements together.

Before:

```text
require (
    github.com/bowerbird-si/laravel-go-locales v0.1.0
    go.laravel.com v0.2.0
)
```

After:

```text
require (
    github.com/bowerbird-si/laravel-go-locales v0.2.0
    go.laravel.com v0.3.0
)
```

To apply the update:

```sh
go get github.com/bowerbird-si/laravel-go-locales@v0.2.0 go.laravel.com@v0.3.0
go mod tidy
```

No changes to this package's API or configuration are needed.

## [0.1.0] - 2026-12-11

### Added

- `Locale`: the enum of every locale of the Laravel-Lang project, with its code, its name and a
  lookup by code. A port of `laravel-lang/locale-list` 20.2.0.
- `NativeNames`: the name of every locale as every locale writes it, in three sort orders. A port
  of `laravel-lang/native-locale-names` 2.10.0.
- `LocaleNames.One` and `LocaleNames.All`: a locale with its code, alias, native name and
  localized name. The objects of `laravel-lang/locale-names` 20.2.0.
- `Service`: the service of `laravel-lang/locales` 20.2.0, with and without Laravel for Go. It
  lists the available, installed, uninstalled and protected locales, resolves aliases, names the
  current locale and sets it on the context of a request, job or command.
- `AcceptsInput` and `Normalize`: the two calls of `Locales` that PHP needs for a value it didn't
  type.
- The `laravellocales` package for Laravel for Go: `New` and `Register`, which install the service
  the `Locales` facade resolves in PHP, `Config`, `From`, a helper for each call of the facade that
  reads the application, and the `LocaleUpdated` event. `AcceptsInput` and `Normalize` are in the
  root package, and there is no `Reload`.
