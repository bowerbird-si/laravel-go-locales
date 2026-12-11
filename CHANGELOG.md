# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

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
