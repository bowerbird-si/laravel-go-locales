// Package laravellocales installs the locale service in a Laravel for Go application: the
// configuration, the service and the helpers of PHP's laravel-lang/locales.
//
// A Go port of three packages of [Laravel-Lang](https://laravel-lang.com), all MIT:
// [laravel-lang/locales] 20.2.0, [laravel-lang/locale-list] 20.2.0 and
// [laravel-lang/native-locale-names] 2.10.0. The data and the service are in the root package
// [locales], which also runs without the framework.
//
// Install the package in bootstrap/app.go, then read the service from any context that carries
// the application, or call the helpers of this package:
//
//	laravel.Options{
//		Packages: []laravel.Package{
//			laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
//				cfg.Aliases = locales.Aliases{{Canonical: "de_CH", Alias: "de-CH"}}
//			}),
//		},
//	}
//
//	// PHP: Locales::installed()
//	installed := laravellocales.Installed(r, true)
//
// Laravel for Go has no application locale of its own, so this package holds it: the locale and
// the fallback locale come from APP_LOCALE and APP_FALLBACK_LOCALE, [Set] changes the locale of
// the current request, job or command, and the aliases are set in the [Config].
//
// Community package, not affiliated with Laravel.
//
// [laravel-lang/locales]: https://github.com/Laravel-Lang/locales
// [laravel-lang/locale-list]: https://github.com/Laravel-Lang/locale-list
// [laravel-lang/native-locale-names]: https://github.com/Laravel-Lang/native-locale-names
package laravellocales
