# laravel-go-locales

Go port of [`laravel-lang/locales`](https://github.com/Laravel-Lang/locales), [`laravel-lang/locale-list`](https://github.com/Laravel-Lang/locale-list), [`laravel-lang/native-locale-names`](https://github.com/Laravel-Lang/native-locale-names), [`laravel-lang/http-statuses`](https://github.com/Laravel-Lang/http-statuses) and [`laravel-lang/attributes`](https://github.com/Laravel-Lang/attributes): locale codes, names, HTTP status text, validation attribute labels and the locale service for Laravel for Go.

Laravel-Lang publishes translations for 129 locales, each known by a canonical code such as `fr`,
`pt_BR` or `sr_Latn_ME`. This module brings its data and locale packages to Go:

- **The codes.** `Locale` has one constant per locale, named as PHP declares the cases.
- **The names.** Every locale's name in every other locale: `Deutsch` in German, `Allemand` in
  French, `Німецька` in Ukrainian. The native names are one list of them.
- **HTTP status messages.** The `httpstatuses` subpackage holds 78 status keys (`unknownError`, `0`,
  `100` to `599`) and 76 English status phrases in all 129 locales, with English fallback.
- **Validation attribute labels.** The `attributes` subpackage holds 127 common form field labels
  (`email`, `first_name`, `password_confirmation` and more) in all 129 locales, with English fallback.
- **The service.** Which locales the application has installed, which are protected because they
  are the current or the fallback locale, which aliases the application uses for them, and how to
  switch the locale of a request.

All data is compiled into the binary from pinned Laravel-Lang releases, and each subpackage embeds
only its own data. The tests compare every list and lookup with fixtures that the PHP packages
generated.

| If you want to… | Read |
| --- | --- |
| Install the package and use it for the first time | [Getting started](getting-started.md) |
| Understand the codes, the names, the lists and the locale of a request | [Locales and names](locales.md) |
| Look up localized HTTP status messages and validation attribute labels | [HTTP statuses and validation attributes](http-statuses-and-attributes.md) |
| Set the locale, the fallback, the aliases or the language directory | [Configuration](configuration.md) |
| Build a language picker, localize validation labels or switch languages | [Cookbook](cookbook.md) |
| Find the Go equivalent of a PHP call | [Migrating from PHP](migrating-from-php.md) |
| Solve a problem | [Troubleshooting](troubleshooting.md) |

Community package, not affiliated with Laravel.
