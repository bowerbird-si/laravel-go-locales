# Configuration

This page lists every setting of the package: the locale and the fallback locale, the aliases, and where the installed locales are found.

## Settings

The settings live in one type, `laravellocales.Config`. The function given to `laravellocales.New`
changes them after the environment was read.

| Setting | Variable | Default | What it does |
| --- | --- | --- | --- |
| `Locale` | `APP_LOCALE` | `en` | The application's locale. PHP: `app.locale`. |
| `FallbackLocale` | `APP_FALLBACK_LOCALE` | `en` | The fallback locale, used when the current one isn't one of the 129. PHP: `app.fallback_locale`. |
| `LangPath` | none | `resources/lang` when it exists, else `lang` in the base path | The directory of the application's translations. PHP: `lang_path()`. |
| `Aliases` | none | empty | A canonical code with the name the application uses for it. PHP: `localization_main.aliases`. |

Laravel for Go has no application locale of its own, so this package holds it. The two variables
are read when the application starts. The other two settings are set in code, in
`bootstrap/app.go`:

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

## The language directory

`Installed` lists the locales whose translations are in the language directory: `resources/lang`
when that directory exists, and `lang` in the application's base path otherwise, unless `LangPath`
says otherwise. An entry that leads out of the base path, a link included, is left out.
[Locales and names](locales.md#the-lists-of-the-service) says which entries count.
