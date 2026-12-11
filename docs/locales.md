# Locales and names

This page explains the three things the package gives: the codes, the names, and the lists of the service, with the locale of a request.

## The codes

Laravel-Lang knows 129 locales, each with a canonical code. `Locale` has one constant per locale,
in the order PHP declares them, and every method that asks for a locale takes a code, an alias, a
`Locale`, or the data of a locale.

```go
french := locales.French
fmt.Println(french.String(), french.Name())

brazilian, ok := locales.LocaleOf("pt_BR")
fmt.Println(brazilian, ok)

_, ok = locales.LocaleOf("PT_BR")
fmt.Println(ok)
```

A code that isn't one of the 129 is never a `Locale`: `LocaleOf` gives false, where PHP's
`Locale::tryFrom()` gives null, and `ParseLocale` returns an error that matches
`locales.ErrUnknownLocale`, where `Locale::from()` throws. `Values` lists every locale in PHP's
order. `Direction` is the other enum of the package: the writing direction of a locale,
`DirectionLeftToRight` (`ltr`) or `DirectionRightToLeft` (`rtl`).

## The names

Every locale has a name in every locale. `NativeNames` gives one list: the name of all 129 locales
as one display locale writes them. `NativeDisplay` (`_native`) is the list of native names, where
each locale is named in its own language.

```go
// PHP: LocaleNames::get()
native := locales.NativeNames("", locales.SortByNone)
fmt.Println(len(native), native[0].Code, native[0].Name)

// PHP: LocaleNames::get('uk', SortBy::Key)
ukrainian := locales.NativeNames("uk", locales.SortByKey)
fmt.Println(ukrainian[slices.IndexFunc(ukrainian, func(name locales.LocaleName) bool { return name.Code == "de" })].Name)

// An unknown display locale gives the native names, as PHP falls back to its default.
fmt.Println(slices.Equal(locales.NativeNames("qwerty", locales.SortByNone), native))

// The names from A to Z: equal names keep the order of the data.
english := locales.NativeNames("en", locales.SortByValue)
fmt.Println(english[0], english[len(english)-1].Name)

// PHP: LocaleNames::$default changed to fr
fmt.Println(locales.NativeNamesWithDefault("fr", "", locales.SortByNone)[0].Name)
```

The lists are data in the binary: nothing is read from disk. `NativeNames` takes the display locale
and one of the three orders: `SortByNone` keeps the order of the data, `SortByKey` sorts by code
and `SortByValue` by name, with equal names keeping the order of the data as PHP's stable sort
does. The list it returns is the caller's to change.

`LocaleNames.One` returns a `LocaleData` with the code, the application's alias for it, the native
name and the localized name:

```go
// PHP: 'aliases' => ['de' => 'de_DE', 'fr' => 'fr_FR']
names := locales.NewLocaleNames(locales.Aliases{{Canonical: "de", Alias: "de_DE"}, {Canonical: "fr", Alias: "fr_FR"}})

// An alias is accepted for the locale and for the display locale.
french, _ := names.One("de_DE", "fr_FR")
fmt.Println(french.Code, french.Alias, french.Native, french.Localized)
```

It prints `fr fr_FR Français Französisch`: the canonical code, the alias the application
configured, the native name and the name in the display locale. An unknown display locale is an
error that matches `locales.ErrUnknownLocale`. `LocaleNames.All` gives every locale of a display
locale, in the order of the data or sorted by localized name.

## The lists of the service

The service reads the application. It has four lists, each by canonical code or by alias:

| List | What it holds |
| --- | --- |
| `Available` | All 129 locales, sorted. |
| `Installed` | The locales whose translations are in the language directory, and the protected ones. |
| `Uninstalled` | The other ones. |
| `Protects` | The current locale and the fallback locale, once each. |

Which locales are installed comes from the names of the entries of the language directory:
`resources/lang` when that directory exists, and `lang` in the application's base path otherwise,
unless the configuration says otherwise.

- an entry directly in it: a directory `lang/fr` or a file `lang/fr.json` installs `fr`; the name
  without its last extension counts, so `lang/sv.txt` installs `sv`;
- a JSON file one level below `vendor`: `lang/vendor/acme/nl.json` installs `nl`.

A name that starts with a dot is skipped, and so is a name that isn't a canonical code or an alias
of one. A PHP file under `vendor`, such as `lang/vendor/acme/auth.php`, doesn't count: PHP reads
only `*.json` there.

```go
// The translations of this application: lang/fr.json and lang/en.json exist.
service := locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: "testdata/lang"}, nil)

// PHP: Locales::data()->installed(), named in the current locale.
installed, _ := service.Data().Installed(context.Background())
for _, locale := range slices.Backward(installed) {
	fmt.Println(locale.Code, locale.Alias, locale.Native)
}
```

## The locale of a context

The service reads the current locale and the fallback locale from the `Application` it was given;
with Laravel for Go they come from `APP_LOCALE` and `APP_FALLBACK_LOCALE`. `Current` gives the
current locale when the project publishes it, and the fallback locale otherwise; `Fallback` gives
`en` when the fallback locale isn't published either.

`Set` changes the locale for the context it returns, when the locale is installed:

```go
// The translations of this application: lang/fr.json and lang/en.json exist.
service := locales.New(locales.Application{
	Locale:         "en",
	FallbackLocale: "en",
	LangPath:       "testdata/lang",
}, locales.Aliases{{Canonical: "fr", Alias: "fr-FR"}})

// PHP: Locales::set('fr-FR'): the alias is accepted, and the context carries the locale.
ctx, change := service.Set(context.Background(), "fr-FR")
fmt.Println(change.Locale, change.Previous, service.Current(ctx, false))

// A locale without translations isn't installed, so nothing happens.
_, change = service.Set(ctx, "de")
fmt.Println(change == nil, service.Current(ctx, true))

// PHP: Locales::installed(), Locales::isProtected('fr')
fmt.Println(service.Installed(ctx, true), service.IsProtected(ctx, "fr-FR"))
```

PHP sets the locale of the whole process, which serves one request. A Go server answers many
requests at once, so the port puts the locale on the context: `Set` returns the context to pass
on, and the one it was given still reads the old locale. With Laravel for Go,
`laravellocales.Set` also tells the `LocaleUpdated` listeners. The next request starts with
`APP_LOCALE` again.

[Cookbook](cookbook.md) shows the switch with a listener, and [Configuration](configuration.md)
the settings.
