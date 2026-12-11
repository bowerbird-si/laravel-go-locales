package locales_test

import (
	"context"
	"fmt"
	"slices"

	"github.com/bowerbird-si/laravel-go-locales"
)

// The quick start: the README shows this program, and CI runs it.
func Example() {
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
	fmt.Println(len(service.Available(ctx, false)))
	current, _ := service.Info(ctx, nil)
	fmt.Println(current.Native)
	fmt.Println(service.Installed(ctx, true))
	// Output:
	// Allemand
	// 日本語 Japans
	// nl en
	// 129
	// Nederlands
	// [en nl]
}

func ExampleNativeNames() {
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
	// Output:
	// 129 af Afrikaans
	// Німецька
	// true
	// {af Afrikaans} Zulu
	// Afrikaans
}

func ExampleLocaleNames_All() {
	names := locales.NewLocaleNames(nil)

	// PHP: app(LocaleNames::class)->all('de')
	all, _ := names.All("de", locales.Unsorted)
	fmt.Println(len(all), all[0].Code, all[0].Localized)

	// PHP: ->all('de', SortDirection::Descending), the codes from Z to A
	descending, _ := names.All("de", locales.Descending)
	fmt.Println(descending[0].Code, descending[len(descending)-1].Code)

	// PHP: ->all(), the native names
	native, _ := names.All(nil, locales.Unsorted)
	fmt.Println(native[0].Native == native[0].Localized)
	// Output:
	// 129 af Afrikaans
	// zu af
	// true
}

func ExampleLocaleNames_One() {
	// PHP: 'aliases' => ['de' => 'de_DE', 'fr' => 'fr_FR']
	names := locales.NewLocaleNames(locales.Aliases{{Canonical: "de", Alias: "de_DE"}, {Canonical: "fr", Alias: "fr_FR"}})

	// An alias is accepted for the locale and for the display locale.
	french, _ := names.One("de_DE", "fr_FR")
	fmt.Println(french.Code, french.Alias, french.Native, french.Localized)

	// A display locale without names is an error that matches ErrUnknownLocale.
	_, err := names.All("qwerty", locales.Unsorted)
	fmt.Println(err)
	// Output:
	// fr fr_FR Français Französisch
	// Unknown locale: qwerty
}

func ExampleLocale() {
	french := locales.French
	fmt.Println(french.String(), french.Name())

	brazilian, ok := locales.LocaleOf("pt_BR")
	fmt.Println(brazilian, ok)

	_, ok = locales.LocaleOf("PT_BR")
	fmt.Println(ok)
	// Output:
	// fr French
	// pt_BR true
	// false
}

func ExampleService_Set() {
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
	// Output:
	// fr en fr
	// true fr-FR
	// [en fr-FR] true
}

func ExampleService_Data() {
	// The translations of this application: lang/fr.json and lang/en.json exist.
	service := locales.New(locales.Application{Locale: "en", FallbackLocale: "en", LangPath: "testdata/lang"}, nil)

	// PHP: Locales::data()->installed(), named in the current locale.
	installed, _ := service.Data().Installed(context.Background())
	for _, locale := range slices.Backward(installed) {
		fmt.Println(locale.Code, locale.Alias, locale.Native)
	}
	// Output:
	// fr fr Français
	// en en English
}

// Every installed locale, named in the current locale, from A to Z.
func ExampleService_namesInTheVisitorsLanguage() {
	// The translations of this application: lang/de.json, lang/en.json and lang/fr.json exist.
	service := locales.New(locales.Application{Locale: "fr", FallbackLocale: "en", LangPath: "testdata/picker"}, nil)
	ctx := context.Background()

	// PHP: app(LocaleNames::class)->all($locale, SortDirection::Ascending)
	all, _ := service.Names().All(service.Current(ctx, false), locales.Ascending)
	installed := service.Installed(ctx, false)
	var names []string
	for _, locale := range all {
		if slices.Contains(installed, locale.Code) {
			names = append(names, locale.Localized)
		}
	}
	fmt.Println(names)
	// Output:
	// [Allemand Anglais Français]
}
