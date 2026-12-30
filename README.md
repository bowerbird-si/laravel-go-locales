# laravel-go-locales

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-locales/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-locales/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-locales) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-locales/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%204%2C582%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`laravel-lang/locales`](https://github.com/Laravel-Lang/locales),
[`laravel-lang/locale-list`](https://github.com/Laravel-Lang/locale-list),
[`laravel-lang/native-locale-names`](https://github.com/Laravel-Lang/native-locale-names),
[`laravel-lang/http-statuses`](https://github.com/Laravel-Lang/http-statuses) and
[`laravel-lang/attributes`](https://github.com/Laravel-Lang/attributes): the canonical
code of every locale the Laravel-Lang project publishes, the name of each locale as every locale writes it,
localized HTTP status messages, localized validation attribute labels, and a service that tells which
locales are installed and protected, resolves aliases and sets the locale.
It runs on Laravel for Go and on plain Go: the root `locales` package holds the locale codes, names and
service; the `httpstatuses` and `attributes` subpackages hold the HTTP status text and validation field
labels without a framework; and `laravellocales` installs them in an application. All data is compiled into
the binary, and the tests compare every list and lookup with fixtures that the PHP packages generate.

**Status:** alpha. The API may still change before 1.0.

## Quick start

Pass the context returned by `laravellocales.Set(ctx, "fr")` to `lang.Get` and `lang.Locale`.
Conversely, `laravellocales.Current(lang.WithLocale(ctx, "fr"), false)` reads French.
The package checks installed languages on a switch. Laravel can select any language.
A different default set in the package keeps the two languages separate. In that case,
use both setters or move the default to the application to share one language.

```sh
go get github.com/bowerbird-si/laravel-go-locales
```

```go
package locales_test

import (
	"context"
	"fmt"
	"slices"

	"github.com/bowerbird-si/laravel-go-locales"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	// The name of every locale, as French writes them, by code.
	french := locales.NativeNames("fr", locales.SortByKey)
	i := slices.IndexFunc(french, func(name locales.LocaleName) bool { return name.Code == "de" })
	fmt.Println(french[i].Name)

	// One locale with its native name and its name in a display locale.
	names := locales.NewLocaleNames(nil)
	japanese, _ := names.One("nl", "ja")
	fmt.Println(japanese.Native, japanese.Localized)

	// The service: Dutch with an English fallback, and no translations installed.
	app := locales.Application{Locale: "nl", FallbackLocale: "en", LangPath: "/path/to/lang"}
	service := locales.New(app, nil)
	ctx := context.Background()
	fmt.Println(service.Current(ctx, true), service.Fallback(ctx, true))
	fmt.Println(len(service.Available(ctx, false)))
	current, _ := service.Info(ctx, nil)
	fmt.Println(current.Native)
	fmt.Println(service.Installed(ctx, true))
	// Output:
	// Allemand
	// 日本語 Japans
	// nl en
	// 129
	// Nederlands
	// [en nl]
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles and runs it.

In a Laravel for Go application, list the package in `bootstrap/app.go`. It reads `APP_LOCALE` and
`APP_FALLBACK_LOCALE`, and the helpers do what the `Locales` facade does in PHP:

```go
laravel.Options{
	Packages: []laravel.Package{
		laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
			// PHP: 'aliases' => ['de_CH' => 'de-CH']
			cfg.Aliases = locales.Aliases{{Canonical: "de_CH", Alias: "de-CH"}}
		}),
	},
}

// PHP: Locales::installed(), Locales::set($locale)
installed := laravellocales.Installed(r, true)
ctx, switched, err := laravellocales.Set(r, "de-CH")
```

The running version of the first calls is `Example` in
[`laravellocales/example_test.go`](laravellocales/example_test.go), and the package is built there as above, in
`Example_aliases`. For localized HTTP status text and validation attribute labels, see `ExampleHTTPStatus`
and `ExampleAbort` there, or import the framework-free `httpstatuses` and `attributes` subpackages directly.
CI compiles and runs every example. The [guide](docs/index.md) covers the names, the lists, HTTP status
text, validation attribute labels, the aliases and the event.

## PHP parity

<!-- kit:parity -->
Follows [laravel-lang/locales](https://github.com/Laravel-Lang/locales) 20.3.1 (commit `bb32600286b8`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 60 | 50 | 10 | 0 | 4,582 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-locales/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

The fixtures are the lists, the lookups and the outcomes that the pinned PHP environment produces with the
Laravel-Lang packages: every display locale in every sort order, every method in thirteen applications,
every kind of argument, and the published HTTP status messages and validation attribute labels across all
129 locales.

## Differences from PHP

Every deliberate difference is listed here. The ones that belong to one ability are `diverged` in
[`parity.toml`](parity.toml), with the tests that hold them.

PHP builds the names and the lists from files. The port compiles them into the binary, so three groups of
helpers have nothing to do:

- **No files to resolve, read or write.** `Path::resolve()`, `Path::exists()`, `Filesystem::load()` and
  `Filesystem::store()` find, read and write the package's JSON files. An empty or unknown locale gives
  the native names in both. A path in the locale, such as `LocaleNames::get('../data/en')`, reaches another
  file in PHP and gives the native names here. A default without names, `LocaleNames::$default` set to a
  locale that has no file, gives an empty list where PHP throws a `TypeError`.
- **No sort helpers for other slices.** `Arr::sortBy()`, `Arr::sort()` and `Arr::ksort()` wrap PHP's
  `asort()` and `ksort()` for any array. Go sorts its own slices; `SortBy` gives the same three orders to
  the names.
- **No reload.** The package compiles names into the binary. Reloading Laravel translations
  does not change those names.

Four come from Go and from the framework:

- **The locale is set on a context.** `Locales::set()` changes the locale of the whole PHP process, which
  serves one request. `laravellocales.Set(ctx, locale)` returns the context to pass on: the locale holds
  for the rest of that request, job or command, and dispatches the same `LocaleUpdated` event. The next
  request starts with `APP_LOCALE` again.
- **No facade.** `Locales::available()` becomes `laravellocales.Available(ctx, true)`, or
  `laravellocales.From(ctx).Available(ctx, true)` on the service.
- **`null` is nil.** A method that takes a locale for PHP's `null` takes nil, so `Info(ctx, nil)` is the
  current locale and `All(nil, …)` reads the native names. A string, a `Locale` and a `LocaleData` pass as
  they are, and a value of another type is no locale: `AcceptsInput` and `Normalize` are PHP's. That is
  wider than `LocaleNames::one()` and `all()`, which take a `Locale`, a string or null for the display
  locale, no `LocaleData` and, for `one()`, no null for the locale itself: the port answers for those as
  the service does.
- **A missing row is an error.** `LocaleNames::one()` with a locale that has no row makes PHP read an
  undefined array key, a warning that Laravel turns into an exception. The port returns an error that
  matches `locales.ErrUnknownLocale`.

One is a check PHP makes for a filesystem that also writes:

- **Any language directory.** `Locales::installed()` throws a `SourcePathException` for an entry of the
  language directory that leads out of the project root, a link included, because PHP's filesystem helper
  also writes there. The port leaves such an entry out and lists the rest, and opens no file. It holds the
  language directory the adapter finds itself to the application's base path, as PHP holds it: one that
  leads out of it gives no installed locale. A language directory set in code is read wherever it is:
  inside the base path under the same rule, and outside it as the boundary of its own. A file, or a path
  that leaves the project through a link or through `..`, gives no installed locale.
- **A code written like an integer.** PHP turns the key of an array that is written like an integer, `"1"`
  or `"10"`, into an integer. An alias configured for such a code then makes `fromAlias()`, `installed()`,
  `isInstalled()`, `info()` and `set()` throw a `TypeError` for any locale whose alias they look up. The
  port stores its keys as strings, so it keeps the code `"1"` and answers as for any other code that is
  no locale: the alias resolves, `toAlias("1")` gives the alias as it does in PHP, and nothing is
  installed for the code, unless another alias makes it the name of a locale. With `"de" => "1"`
  besides `"1" => "fr"`, `fr.json` is installed as `1` and `Info` gives German; `Info` of any other
  such code gives an error that matches `locales.ErrUnknownLocale`.

One is a limit of PHP's own sort:

- **Aliases with no consistent order.** PHP's `sort()` compares two numbers as numbers and any other two
  strings as text, so aliases such as `"2"`, `"10"` and `"1a"` have no order it defines: its answer comes
  from its own sort algorithm. The port's lists keep the same values, in the order of an insertion sort,
  which ends where a sort that demands a total order would fail.

Four apply to HTTP status text and validation attribute labels:

- **Compiled data instead of published files.** PHP publishes `lang/<locale>/http-statuses.php`,
  `lang/<locale>.json` and `lang/<locale>/validation.php` (`attributes`) via `laravel-lang/publisher`. The
  port compiles the same data in published `ksort()` order into the `httpstatuses` and `attributes`
  packages.
- **Standalone fallback is always English.** Laravel's `Translator::get()` uses the application's current
  locale for `null`, `""` and `"0"`, and its configured `app.fallback_locale` for unknown locales (while
  JSON lookups echo the key phrase). The framework-free `httpstatuses` and `attributes` functions carry no
  application state and always fall back to `"en"`. Inside Laravel for Go, `laravellocales` resolves the
  application's current and fallback locales through `Current(ctx, false)`.
- **Missing keys return `("", false)`.** Laravel's `Translator::get()` echoes an unfound translation key
  (such as `"http-statuses.999"`, `"Not A Real Status"` or `"validation.attributes.nonexistent_field"`).
  Go's `httpstatuses.Get`/`Code`/`Message` and `attributes.Get` return `("", false)`;
  `httpstatuses.CodeOrUnknown` returns the locale's `"unknownError"` message, and
  `laravellocales.AttributeLabel` returns `""` so `go.laravel.com/validation` keeps its default field label.
- **Manual wiring for validation labels and HTML error pages.** `go.laravel.com` v0.7.0 has no Go
  validation attribute resolver hook (its validator translates default labels through `go.laravel.com/lang`,
  which this package does not register with) and renders built-in English reason phrases on non-403 HTML error
  pages. Pass `laravellocales.AttributeLabel(r, key)` to `rule.Field(...).Label(...)`, and use
  `laravellocales.Abort(r, status)` for localized JSON responses and 403 pages (or a custom error view /
  `web.Errors.Render` for other HTML error pages).

Getters drop PHP's `get` prefix, and [Migrating from PHP](docs/migrating-from-php.md) maps every call.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-locales
```

Code that doesn't use Laravel for Go imports the root package alone: the same data and the same service,
on a `locales.Application` of its own.

In a Laravel for Go application, list `laravellocales.New()` in `laravel.Options.Packages`. It reads two
variables, `APP_LOCALE` and `APP_FALLBACK_LOCALE`, both `en` by default. The aliases and the language
directory are set in code, in a function given to `New`:

```go
laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
	cfg.Aliases = locales.Aliases{{Canonical: "de_CH", Alias: "de-CH"}}
	cfg.LangPath = "/srv/app/resources/lang"
})
```

[Configuration](docs/configuration.md) lists every setting, the aliases, the language directory and what
to do with a locale that comes from a request. The guide has the rest:

- [Getting started](docs/getting-started.md): install, register, the first calls.
- [Locales and names](docs/locales.md): the codes, the names, the lists and the locale of a request.
- [HTTP statuses and validation attributes](docs/http-statuses-and-attributes.md): localized status text, field labels and Laravel for Go wiring.
- [Configuration](docs/configuration.md): the settings and the language directory.
- [Cookbook](docs/cookbook.md): a language picker, localized validation labels, localized errors, switching languages.
- [Migrating from PHP](docs/migrating-from-php.md): each PHP call and its Go equivalent.
- [Troubleshooting](docs/troubleshooting.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-locales` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

The `locales`, `httpstatuses` and `attributes` packages import the standard library only; `laravellocales`
adds Laravel for Go. The framework-free packages are tested on 64-bit platforms and on 32-bit ones
(`GOARCH=386`).

<!-- kit:counts -->
91 tests · 4,582 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-locales`](https://github.com/bowerbird-si/laravel-rust-locales): the Rust version of this package.
- [`laravel-go-countries`](https://github.com/bowerbird-si/laravel-go-countries): country and currency data by ISO code, with Laravel validation rules.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [`laravel-lang/locales`](https://github.com/Laravel-Lang/locales) 20.3.1,
[`laravel-lang/locale-list`](https://github.com/Laravel-Lang/locale-list) 20.3.1,
[`laravel-lang/native-locale-names`](https://github.com/Laravel-Lang/native-locale-names) 2.10.0,
[`laravel-lang/http-statuses`](https://github.com/Laravel-Lang/http-statuses) 20.3.1,
[`laravel-lang/attributes`](https://github.com/Laravel-Lang/attributes) 20.3.1 and
[`laravel-lang/library`](https://github.com/Laravel-Lang/library) 20.3.1, all MIT,
which supply the API and all of the data, and on the `LocaleData` objects of
[`laravel-lang/locale-names`](https://github.com/Laravel-Lang/locale-names) 20.3.1. Their licence notices
are in [NOTICE](NOTICE).

## Status and licence

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Maintenance status: active.

Community package, not affiliated with Laravel.
