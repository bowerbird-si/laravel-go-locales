# Getting started

This page shows how to add laravel-go-locales to a project, register it in a Laravel for Go application, and make the first calls.

## Install

Add the module:

```sh
go get github.com/bowerbird-si/laravel-go-locales
```

Use Go 1.27 or later. For names and codes without a framework, import the root
package `locales` alone; import `httpstatuses` or `attributes` for localized HTTP status messages
and validation attribute labels. The `laravellocales` adapter requires `go.laravel.com` v0.7.0.

## Register the package

In the application's `bootstrap/app.go`, list the package:

```go
laravel.Options{
	Packages: []laravel.Package{
		laravellocales.New(),
	},
}
```

That is the whole setup. The package reads `APP_LOCALE` and `APP_FALLBACK_LOCALE`, both `en` when
they aren't set, and installs the service.

## First calls

The helpers of the `laravellocales` package work anywhere inside the application: in a handler, a
job, a command or a listener. Each takes the context of the request, job or command.

```go
settings := laraveltest.Config()
settings.App.Locale, settings.App.FallbackLocale = "fr", "de"
app, err := laravel.New(laravel.Options{
	Config: settings,
	Env: config.NewEnv(nil),
	Packages: []laravel.Package{
		laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
			cfg.LangPath = "../testdata/lang"
		}),
	},
})
if err != nil {
	log.Fatal(err)
}
defer app.Close()

// PHP: Locales::available(), Locales::current(), Locales::fallback()
ctx := app.Context(context.Background())
fmt.Println(len(laravellocales.Available(ctx, false)), laravellocales.Current(ctx, false), laravellocales.Fallback(ctx, false))

// PHP: Locales::info('fr')
french, _ := laravellocales.Info(ctx, "fr")
fmt.Println(french.Native, french.Localized)

// PHP: Locales::set('en'). The context to pass on comes back.
ctx, switched, _ := laravellocales.Set(ctx, "en")
fmt.Println(switched, laravellocales.Current(ctx, false))
```

It prints that of 129 locales the current one is `fr` and the fallback `de`, that French calls
itself `Français` and is named `Français` in French, and that `en` is set on the context that
`Set` returned. `Info(ctx, nil)` gives the current locale.

## The names without an application

The names and the codes need no service. They are data in the binary:

```go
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
```

German is `Allemand` in French, Japanese is `日本語` and `Japans` in Dutch, and the service reads
the locale and the fallback of the `Application` it was given.

## Next

[Locales and names](locales.md) explains the lists the service gives and how the locale of a
request is kept; [HTTP statuses and validation attributes](http-statuses-and-attributes.md) covers
localized status text and form field labels; [Configuration](configuration.md) has the settings.
