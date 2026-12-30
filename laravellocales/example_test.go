package laravellocales_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"slices"

	"github.com/bowerbird-si/laravel-go-locales"
	"github.com/bowerbird-si/laravel-go-locales/laravellocales"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
)

// The quick start of the Laravel for Go adapter: the README shows this program, and CI runs it.
// The language directory holds en.json and fr.json.
func Example() {
	settings := laraveltest.Config()
	settings.App.Locale, settings.App.FallbackLocale = "fr", "de"
	app, err := laravel.New(laravel.Options{
		Config: settings,
		Env:    config.NewEnv(nil),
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
	// Output:
	// 129 fr de
	// Français Français
	// true en
}

// A language picker: every installed locale under its native name, with the alias to submit.
func Example_languagePicker() {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Env:    config.NewEnv(nil),
		Packages: []laravel.Package{
			laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
				cfg.LangPath = "../testdata/lang"
				cfg.Aliases = locales.Aliases{{Canonical: "fr", Alias: "fr-FR"}}
			}),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	ctx := app.Context(context.Background())

	installed, _ := laravellocales.Data(ctx).Installed(ctx)
	for _, locale := range slices.Backward(installed) {
		fmt.Println(locale.Alias, locale.Native)
	}
	// Output:
	// fr-FR Français
	// en English
}

// PHP: 'aliases' => ['de' => 'de-DE']
func Example_aliases() {
	settings := laraveltest.Config()
	settings.App.Locale, settings.App.FallbackLocale = "fr", "de"
	app, err := laravel.New(laravel.Options{
		Config: settings,
		Env:    config.NewEnv(nil),
		Packages: []laravel.Package{
			laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
				cfg.LangPath = "../testdata/lang"
				cfg.Aliases = locales.Aliases{{Canonical: "de", Alias: "de-DE"}}
			}),
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()
	ctx := app.Context(context.Background())

	// PHP: Locales::toAlias('de'), Locales::fromAlias('de-DE'), Locales::fallback()
	alias, _ := laravellocales.ToAlias(ctx, "de")
	code, _ := laravellocales.FromAlias(ctx, "de-DE")
	fmt.Println(alias, code, laravellocales.Fallback(ctx, true))
	fmt.Println(laravellocales.Installed(ctx, true))

	// An alias is accepted wherever a locale is.
	fmt.Println(laravellocales.IsAvailable(ctx, "de-DE"), laravellocales.IsInstalled(ctx, "de-DE"))
	// Output:
	// de-DE de de-DE
	// [de-DE en fr]
	// true true
}

// Use the same locale for status messages and validation labels.
func ExampleHTTPStatus() {
	settings := laraveltest.Config()
	settings.App.Locale, settings.App.FallbackLocale = "fr", "de"
	app, err := laravel.New(laravel.Options{
		Config:   settings,
		Env:      config.NewEnv(nil),
		Packages: []laravel.Package{laravellocales.New()},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	ctx := app.Context(context.Background())
	message, _ := laravellocales.HTTPStatus(ctx, 404)
	fmt.Println(message)
	fmt.Println(laravellocales.AttributeLabel(ctx, "first_name"))
	// Output:
	// Non trouvé
	// prénom
}

// Supply a localized status message to the framework's error renderer.
func ExampleAbort() {
	settings := laraveltest.Config()
	settings.App.Locale, settings.App.FallbackLocale = "fr", "de"
	app, err := laravel.New(laravel.Options{
		Config:   settings,
		Env:      config.NewEnv(nil),
		Packages: []laravel.Package{laravellocales.New()},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer app.Close()

	response := laravellocales.Abort(app.Context(context.Background()), http.StatusNotFound)
	fmt.Println(response.Status)
	// Output: 404
}
