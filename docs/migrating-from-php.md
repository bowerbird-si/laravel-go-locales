# Migrating from PHP

This page maps each call of the PHP packages to Go, for code moving from `laravel-lang/locales`, `laravel-lang/locale-list`, `laravel-lang/native-locale-names`, `laravel-lang/http-statuses` and `laravel-lang/attributes`. It ends with every deliberate difference.

## Calls

In a Laravel for Go application the helpers of the `laravellocales` package do what the `Locales`
facade does. Each takes the context of the request, job or command. The service itself is
`laravellocales.From(ctx)`.

| PHP | Go |
| --- | --- |
| `Locale::French->value` | `locales.French.String()` |
| `Locale::French->name` | `locales.French.Name()` |
| `Locale::tryFrom('pt_BR')` | `locales.LocaleOf("pt_BR")` |
| `Locale::from('pt_BR')` | `locales.ParseLocale("pt_BR")` |
| `Locale::cases()`, `Locale::values()`, `Locale::collection()` | `locales.Values()` |
| `Direction::LeftToRight->value` | `locales.DirectionLeftToRight.String()` |
| `Direction::tryFrom('rtl')` | `locales.DirectionOf("rtl")` |
| `LocaleNames::get($locale, $sortBy)` | `locales.NativeNames(display, sort)` |
| `LocaleNames::get()` | `locales.NativeNames("", locales.SortByNone)` |
| `LocaleNames::$default = 'fr'` | `locales.NativeNamesWithDefault("fr", display, sort)` |
| `app(LocaleNames::class)->one($for, $locale)` | `locales.NewLocaleNames(aliases).One(for, locale)` |
| `app(LocaleNames::class)->all($for, $direction)` | `locales.NewLocaleNames(aliases).All(for, direction)` |
| `Locales::available()` | `laravellocales.Available(ctx, true)` |
| `Locales::installed(false)` | `laravellocales.Installed(ctx, false)` |
| `Locales::uninstalled()` | `laravellocales.Uninstalled(ctx, true)` |
| `Locales::protects()` | `laravellocales.Protects(ctx, true)` |
| `Locales::current()` | `laravellocales.Current(ctx, true)` |
| `Locales::fallback()` | `laravellocales.Fallback(ctx, true)` |
| `Locales::isAvailable($locale)` | `laravellocales.IsAvailable(ctx, locale)` |
| `Locales::isInstalled($locale)` | `laravellocales.IsInstalled(ctx, locale)` |
| `Locales::isProtected($locale)` | `laravellocales.IsProtected(ctx, locale)` |
| `Locales::info('fr')` | `laravellocales.Info(ctx, "fr")` |
| `Locales::info()` | `laravellocales.Info(ctx, nil)` |
| `Locales::set($locale)` | `laravellocales.Set(ctx, locale)` |
| `Locales::fromAlias($locale)` | `laravellocales.FromAlias(ctx, locale)` |
| `Locales::toAlias($locale)` | `laravellocales.ToAlias(ctx, locale)` |
| `Locales::data()->installed()` | `laravellocales.Data(ctx).Installed(ctx)` |
| `Locales::data()->available()`, `->uninstalled()`, `->protects()` | the same names on `laravellocales.Data(ctx)` |
| `Locales::data()->current()`, `->fallback()` | the same names on `laravellocales.Data(ctx)` |
| `Locales::acceptsInput($value)` | `locales.AcceptsInput(value)` |
| `Locales::normalize($value)` | `locales.Normalize(value)` |
| `config('localization_main.aliases')` | `laravellocales.Config.Aliases` |
| `__('http-statuses.404', locale: 'fr')` | `httpstatuses.Code("fr", 404)` or `httpstatuses.Get("fr", "404")` |
| `__('http-statuses.404')` | `laravellocales.HTTPStatus(ctx, 404)` |
| `__('http-statuses.unknownError')` | `laravellocales.HTTPStatusOrUnknown(ctx, status)` or `laravellocales.HTTPStatusKey(ctx, httpstatuses.UnknownErrorKey)` |
| `__('Not Found', locale: 'fr')` | `httpstatuses.Message("fr", "Not Found")` |
| `__('Not Found')` | `laravellocales.HTTPStatusMessage(ctx, "Not Found")` |
| `__('http-statuses', locale: 'fr')` | `httpstatuses.All("fr")` |
| `abort(404, __('http-statuses.404'))` | `laravellocales.Abort(r, http.StatusNotFound)` |
| `__('validation.attributes.email', locale: 'fr')` | `attributes.Get("fr", "email")` |
| `__('validation.attributes.email')` | `laravellocales.Attribute(ctx, "email")` or `laravellocales.AttributeLabel(ctx, "email")` |
| `__('validation.attributes', locale: 'fr')` | `attributes.All("fr")` |

A few of them, side by side:

```php
// PHP
use LaravelLang\Locales\Facades\Locales;
use LaravelLang\NativeLocaleNames\LocaleNames;

$installed = Locales::installed();
$info = Locales::info('fr');
$names = LocaleNames::get(Locale::French, SortBy::Key);
```

```go
installed := laravellocales.Installed(ctx, true)
info, err := laravellocales.Info(ctx, "fr")
names := locales.NativeNames(locales.French.String(), locales.SortByKey)
```

## Arguments

- PHP's union type `Locale|LocaleData|string|null` is `Arg`, which is any: a string (a canonical
  code or an alias), a `locales.Locale`, a `locales.LocaleData` or nil. `locales.AcceptsInput`
  says whether a value is one, and a value of another type is no locale: the lookups that can fail
  give an error that matches `locales.ErrInvalidArgument`, and the others answer as for no locale.
  `LocaleNames.One` and `All` take `Arg` too, which is wider than PHP: `one()` and `all()` take a
  `Locale`, a string or null for the display locale, no `LocaleData`, and `one()` no null for the
  locale itself.
- PHP's boolean argument `$aliased` stays one argument: `Available(ctx, true)` gives aliases, and
  `Available(ctx, false)` canonical codes.
- A method that answers `null` in PHP returns a second value of false. A method that throws returns
  an error: `locales.ErrUnknownLocale`, whose message is PHP's (`Unknown locale: qwerty`).
- `Locales::set()` returns nothing. `laravellocales.Set` returns the context to pass on, whether
  the locale was set, and the error of a listener.

## Differences from PHP

Every difference is listed in the README. The ones that belong to one ability are `diverged` in
[`parity.toml`](../parity.toml).

- **The locale is set on a context.** `laravellocales.Set` returns the context that carries the
  locale for the rest of the request, job or command, and dispatches `LocaleUpdated`. PHP changes
  the locale of the whole process. The next request starts with `APP_LOCALE` again.
- **No reload.** `Locales::reload()` forgets PHP's translator. Laravel for Go has `go.laravel.com/lang`;
  this package's names are already in memory and do not read it.
- **No file helpers.** `Path::resolve()`, `Path::exists()`, `Filesystem::load()` and
  `Filesystem::store()` have no file to work on. An empty or unknown locale gives the native names
  in both; a path in the locale, such as `../data/en`, gives the native names here and reaches
  another file in PHP. A default without names, `LocaleNames::$default` set to a locale that has
  no file, gives an empty list where PHP throws a `TypeError`.
- **No `Arr` helpers.** `Arr::sort()`, `Arr::ksort()` and `Arr::sortBy()` wrap PHP's sort functions
  for any array. Go sorts its own slices, and `SortBy` orders the names.
- **Any language directory.** `Installed` leaves out an entry that leads out of the project root, a
  link included: PHP throws a `SourcePathException` for it, because its filesystem helper also
  writes there, and this package opens no file. It holds the language directory the adapter finds
  itself to the application's base path: one that is a link out of it gives no installed locale. A
  language directory set in code is read wherever it is: inside the base path under the same rule,
  and outside it as the boundary of its own. A file, or a path that leaves the project through a
  link or through `..`, gives no installed locale, where PHP throws.
- **A code written like an integer.** PHP turns the key of an array that is written like an
  integer, `"1"` or `"10"`, into an integer, and an alias configured for such a code then makes
  `fromAlias()`, `installed()`, `isInstalled()`, `info()` and `set()` throw a `TypeError`. The port
  stores its keys as strings and keeps the code `"1"`: the alias resolves, and a call that PHP
  fails answers as for a code the project doesn't publish, unless another alias makes `"1"` the
  name of a locale. With `"de" => "1"`, `fr.json` is installed as `1` and `Info` gives German.
- **A missing row is an error.** `LocaleNames::one()` with a locale that has no row makes PHP read
  an undefined array key (a warning, which Laravel turns into an exception). The port returns an
  error that matches `locales.ErrUnknownLocale`.
- **Aliases with no consistent order.** Aliases such as `"2"`, `"10"` and `"1a"` have no order
  PHP's `sort()` defines; the port's lists keep the same values in the order of an insertion sort.
- **No `lang:add` / `lang:update` publisher commands.** In PHP, `laravel-lang/http-statuses` and
  `laravel-lang/attributes` are published into `lang/<locale>/` files by `laravel-lang/publisher`.
  Here the translated data is compiled in published `ksort()` order into the `httpstatuses` and
  `attributes` packages.
- **Standalone fallback is always English.** Laravel's `Translator::get()` uses the application's
  current locale for `null`, `""` and `"0"` and `app.fallback_locale` for unknown locales. The
  framework-free `httpstatuses` and `attributes` functions always fall back to `"en"`;
  `laravellocales` helpers use the application's current and fallback locales.
- **Missing keys return `("", false)`.** Laravel's `Translator::get()` echoes an unfound key such
  as `"http-statuses.999"` or `"validation.attributes.nonexistent_field"`. Go returns `("", false)`
  (or `"unknownError"` via `httpstatuses.CodeOrUnknown`, and `""` via `laravellocales.AttributeLabel`).
- **Manual validation and HTML error wiring.** `go.laravel.com` v0.7.0 has no Go validation
  attribute resolver hook (its validator translates default labels through `go.laravel.com/lang`,
  which this package does not register with) and renders built-in English reason phrases on non-403 HTML error pages. Pass
  `laravellocales.AttributeLabel(r, key)` to `rule.Field(...).Label(...)`, and use
  `laravellocales.Abort(r, status)` (plus custom error views or `web.Errors.Render` for HTML error
  pages). See [HTTP statuses and validation attributes](http-statuses-and-attributes.md).

## Traps

- `LocaleOf` is case-sensitive, like `Locale::tryFrom()`: `FR` is not a locale.
- `""` and `"0"` are no locales in PHP, and they are none here: they are never available and never
  installed. Pass nil for PHP's `null`.
- `Installed` reads the directory when it is called. A file added at runtime counts at the next
  call.
- The lists are sorted with PHP's `sort()`, which compares two numeric strings as numbers. An alias
  such as `"10"` sorts after `"9"`, and `"01"` and `"1"` are one value in a list.
- A locale that comes from a request is looked up and never used as a path. Limit its length
  before the call, and quote it in logs: the error for an unknown locale repeats the value, as
  PHP's exception does.
