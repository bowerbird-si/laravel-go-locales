# Configuration

This page lists every setting of the package: the locale and the fallback locale, the aliases, and where the installed locales are found.

## Settings

Pass the context returned by `laravellocales.Set(ctx, "fr")` to `lang.Get` and `lang.Locale`.
Conversely, `laravellocales.Current(lang.WithLocale(ctx, "fr"), false)` reads French.
The package checks installed languages on a switch. Laravel can select any language.
A different default set in the package keeps the two languages separate. In that case,
use both setters or move the default to the application to share one language.

The settings live in one type, `laravellocales.Config`. The function given to `laravellocales.New`
changes them after the environment was read.

| Setting | Variable | Default | What it does |
| --- | --- | --- | --- |
| `Locale` | `APP_LOCALE` | `en` | The application's locale. PHP: `app.locale`. |
| `FallbackLocale` | `APP_FALLBACK_LOCALE` | `en` | The fallback locale, used when the current one isn't one of the 129. PHP: `app.fallback_locale`. |
| `LangPath` | none | `resources/lang` when it exists, else `lang` in the base path | The directory of the application's translations. PHP: `lang_path()`. |
| `Aliases` | none | empty | A canonical code with the name the application uses for it. PHP: `localization_main.aliases`. |

The other two
settings are set in code, in `bootstrap/app.go`:

```go
laravellocales.New(func(cfg *laravellocales.Config, env *config.Env) {
	// PHP: 'aliases' => ['de_CH' => 'de-CH', 'pt_BR' => 'pt-br']
	cfg.Aliases = locales.Aliases{{Canonical: "de_CH", Alias: "de-CH"}, {Canonical: "pt_BR", Alias: "pt-br"}}
	cfg.LangPath = "/srv/app/resources/lang"
})
```

## Aliases

An alias is the name an application uses for a locale instead of its canonical code, for example
`de-CH` in a URL for `de_CH`. Matching is case-sensitive, as in PHP. Every list method takes one
argument: `true` to get aliases, `false` to get canonical codes.

```go
// The application was configured with 'aliases' => ['de' => 'de-DE'] and APP_FALLBACK_LOCALE=de.
// PHP: Locales::toAlias('de'), Locales::fromAlias('de-DE'), Locales::fallback()
alias, _ := laravellocales.ToAlias(ctx, "de")
code, _ := laravellocales.FromAlias(ctx, "de-DE")
fmt.Println(alias, code, laravellocales.Fallback(ctx, true))
fmt.Println(laravellocales.Installed(ctx, true))

// An alias is accepted wherever a locale is.
fmt.Println(laravellocales.IsAvailable(ctx, "de-DE"), laravellocales.IsInstalled(ctx, "de-DE"))
```

It prints `de-DE de de-DE`, then `[de-DE en fr]`, then `true true`: the running version is
`Example_aliases` in [`laravellocales/example_test.go`](../laravellocales/example_test.go).

Give each locale a distinct alias that is no other locale's canonical code, as PHP's documentation
asks: with the same alias for two codes, the pair given later wins it, and a code named like
another's alias resolves to that other locale. `Aliases` is a list of pairs in the order the
application gives them, as PHP keeps an array.

Don't configure a code that is written like an integer, such as `"1"`: PHP turns such a key into
an integer and then fails on every lookup of its alias. The port stores its keys as strings, so
`"1"` stays a code that is no locale: nothing is installed for it, unless another alias makes
`"1"` the name of a locale. The README's [Differences from PHP](../README.md#differences-from-php)
has both answers.

## The language directory

`Installed` lists the locales whose translations are in the language directory: `resources/lang`
when that directory exists, and `lang` in the application's base path otherwise, unless `LangPath`
says otherwise. [Locales and names](locales.md#the-lists-of-the-service) says which entries count.

The package holds the directory it finds itself to the base path, as PHP holds it: an entry that
leads out of the base path, a link included, is left out, and a language directory that is itself
a link out of it gives no installed locale.

A `LangPath` set in code is read wherever it is, whether it is absolute or relative to the working
directory. Inside the base path it follows the same rule as the directory the package finds: its
entries may lead anywhere in the base path, as in PHP. Outside the base path, where PHP refuses
the whole list, the directory is the boundary of its own: its entries may lead anywhere inside it
and nowhere outside it.

A path is resolved as PHP's `realpath()` resolves it: `..` counts after the links before it were
resolved. A missing language directory gives no installed locale in both. A file, or a path that
leaves the project through a link or through `..`, gives none here, where PHP throws a
`SourcePathException`.

## A locale from a request

A locale that comes from a request, a route parameter, a header or a session value, is only looked
up: it is compared with the canonical codes and the aliases, and it is never used as a path. Two
things are up to the application:

- Limit the length of the value before the call. The error for an unknown locale repeats the value
  it was given, as PHP's exception does, so a log line that prints it is as long as the value.
- Quote the value when it is logged, as any other input: it can hold line breaks and control
  characters.

`IsInstalled` and `Set` read the language directory only for a code their list can hold: a
canonical code, an alias, the current or the fallback locale, or a numeral where an alias is one.
Any other string costs no reading of the directory.
