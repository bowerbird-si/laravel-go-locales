package laravellocales

import (
	"context"
	"slices"

	"github.com/bowerbird-si/laravel-go-locales"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/lang"
)

// Package registers the locale service. Its zero value installs the settings PHP ships: en as
// the locale and as the fallback locale, and no aliases.
//
// The environment configures it: APP_LOCALE and APP_FALLBACK_LOCALE, both en when they aren't
// set. To set the aliases or the language directory in code, pass functions to [New].
type Package struct {
	configure []func(cfg *Config, env *config.Env)
}

// New returns the package. Each function runs after the environment is read, so code decides:
// it can set the aliases and the language directory, and change the locales.
//
//	laravellocales.New(func(cfg *laravellocales.Config, env *config.Env) {
//		cfg.Aliases = locales.Aliases{{Canonical: "de_CH", Alias: "de-CH"}}
//	})
func New(configure ...func(cfg *Config, env *config.Env)) Package {
	return Package{configure: slices.Clone(configure)}
}

// service is what Register installs. The type belongs to this package, so the application finds
// it with [From] and no other package can register it.
type service struct {
	locales *locales.Service
}

// Register builds the locale service of the application and installs it. PHP: the container
// resolves MainService for the Locales facade, on config('localization_main.aliases'). Laravel may
// call Register more than once for one Package, so it keeps nothing on the package: one Package
// value serves several applications.
func (p Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	settings := app.Config().App
	cfg := Config{Locale: settings.Locale, FallbackLocale: settings.FallbackLocale}
	for _, configure := range p.configure {
		if configure != nil {
			configure(&cfg, env)
		}
	}
	base := app.Config().App.BasePath
	path := cfg.langPath(base)
	svc := locales.New(locales.Application{
		Locale:         cfg.Locale,
		FallbackLocale: cfg.FallbackLocale,
		LangPath:       path,
		ProjectRoot:    cfg.projectRoot(base, path),
	}, cfg.Aliases)
	if cfg.Locale == settings.Locale {
		svc = svc.WithLanguage(lang.Locale, lang.WithLocale)
	}
	app.Services(&service{locales: svc})
	return nil
}

// From returns the application's locale service. PHP: the container binding behind the Locales
// facade. Like laravel.ServicesOf, it panics when ctx doesn't carry the application: pass the
// request, or the ctx that a handler, job, listener or command received.
func From(ctx context.Context) *locales.Service {
	return laravel.ServicesOf[*service](ctx).locales
}
