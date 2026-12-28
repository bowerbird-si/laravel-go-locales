// Package laravellocales installs the locale service in a Laravel for Go application: the
// configuration, the service and the helpers of PHP's laravel-lang/locales.
//
// A Go port of five packages of [Laravel-Lang](https://laravel-lang.com), all MIT:
// [laravel-lang/locales] 20.3.1, [laravel-lang/locale-list] 20.3.1,
// [laravel-lang/native-locale-names] 2.10.0, [laravel-lang/http-statuses] 20.3.1 and
// [laravel-lang/attributes] 20.3.1. The data and the service are in the root package
// [locales] and the framework-free subpackages [httpstatuses] and [attributes].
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
// Laravel for Go has config.App.Locale, config.App.FallbackLocale, and go.laravel.com/lang; this
// package does not read them yet and holds its own context locale: the locale and
// the fallback locale come from APP_LOCALE and APP_FALLBACK_LOCALE, [Set] changes the locale of
// the current request, job or command, and the aliases are set in the [Config].
//
// [HTTPStatus] and [Abort] use the current request locale to look up messages
// from PHP's laravel-lang/http-statuses. [AttributeLabel] supplies localized
// field labels from PHP's laravel-lang/attributes to validation rules.
//
// Community package, not affiliated with Laravel.
//
// [laravel-lang/locales]: https://github.com/Laravel-Lang/locales
// [laravel-lang/locale-list]: https://github.com/Laravel-Lang/locale-list
// [laravel-lang/native-locale-names]: https://github.com/Laravel-Lang/native-locale-names
// [laravel-lang/http-statuses]: https://github.com/Laravel-Lang/http-statuses
// [laravel-lang/attributes]: https://github.com/Laravel-Lang/attributes
package laravellocales
