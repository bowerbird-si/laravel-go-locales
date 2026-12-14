// Package locales holds the locale data of the Laravel-Lang project, without a framework.
//
// It is a Go port of three packages of [Laravel-Lang](https://laravel-lang.com), all MIT:
//
//   - [laravel-lang/locale-list] 20.3.1: [Locale], the canonical code of every locale the project
//     publishes, and [Direction], the writing direction;
//   - [laravel-lang/native-locale-names] 2.10.0: [NativeNames], the name of every locale as it is
//     written in each of them;
//   - [laravel-lang/locales] 20.3.1: [Service], which tells which locales are installed and
//     protected, resolves aliases and sets the locale, with the [LocaleData] of its dependency
//     laravel-lang/locale-names 20.3.1 ([LocaleNames.One] and [LocaleNames.All]).
//
// The module also includes framework-free packages for Laravel-Lang HTTP status
// messages (github.com/bowerbird-si/laravel-go-locales/httpstatuses) and validation
// attribute labels (github.com/bowerbird-si/laravel-go-locales/attributes).
//
// The names are compiled into the binary. Nothing is read from disk at runtime, apart from the
// names of the entries in the application's language directory, which say which locales are
// installed. The tests compare every list with fixtures that the PHP packages generated.
//
//	// The name of every locale, as French writes them, by code.
//	french := locales.NativeNames("fr", locales.SortByKey)
//
//	// One locale with its native name and its name in a display locale.
//	names := locales.NewLocaleNames(nil)
//	japanese, _ := names.One("nl", "ja")
//	fmt.Println(japanese.Native, japanese.Localized)
//
//	// The service of an application: Dutch with an English fallback, no translations installed.
//	app := locales.Application{Locale: "nl", FallbackLocale: "en", LangPath: "/path/to/lang"}
//	service := locales.New(app, nil)
//	ctx := context.Background()
//	fmt.Println(service.Current(ctx, true), service.Fallback(ctx, true))
//
// Community package, not affiliated with Laravel.
//
// [laravel-lang/locale-list]: https://github.com/Laravel-Lang/locale-list
// [laravel-lang/native-locale-names]: https://github.com/Laravel-Lang/native-locale-names
// [laravel-lang/locales]: https://github.com/Laravel-Lang/locales
package locales
