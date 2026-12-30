package laravellocales_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/bowerbird-si/laravel-go-locales"
	"github.com/bowerbird-si/laravel-go-locales/laravellocales"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/lang"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// application is an application of the project in root, with en as its locale and as its fallback
// locale, and the options applied to it.
func application(t *testing.T, root string, options laravel.Options) *laraveltest.Client {
	t.Helper()
	if len(options.Packages) == 0 {
		options.Packages = []laravel.Package{laravellocales.New()}
	}
	return laraveltest.New(t, options, laraveltest.Env(map[string]string{
		"APP_BASE_PATH": root, "APP_LOCALE": "en", "APP_FALLBACK_LOCALE": "en",
	}))
}

// The provider reads the environment and registers the service on the application's paths.
func TestProviderRegistersTheService(t *testing.T) {
	client, root := project(t, scenarios[0])
	ctx := client.Context()
	service := laravellocales.From(ctx)
	if got := len(service.Available(ctx, false)); got != 129 {
		t.Errorf("Available lists %d locales, want 129", got)
	}
	if got := laravellocales.Current(ctx, true); got != "fr" {
		t.Errorf("Current gives %q, want fr from APP_LOCALE", got)
	}
	if got := laravellocales.Fallback(ctx, true); got != "de" {
		t.Errorf("Fallback gives %q, want de from APP_FALLBACK_LOCALE", got)
	}
	if aliases := service.Aliases(); len(aliases) != 0 {
		t.Errorf("the service has the aliases %v, want none", aliases)
	}
	if app := service.Application(); app.LangPath != filepath.Join(root, "lang") || app.ProjectRoot != root {
		t.Errorf("the service reads %q in %q, want lang in the application's base path", app.LangPath, app.ProjectRoot)
	}
	if !laravellocales.IsInstalled(ctx, "nl") {
		t.Error("nl isn't installed, but lang/vendor/acme/nl.json is in the project")
	}
	if got := laravellocales.Current(client.Context(), false); got != "fr" {
		t.Errorf("Current gives %q on a second context, want fr", got)
	}
}

// The provider takes the aliases from the configuration, and code can set them.
func TestAliasesComeFromTheConfiguration(t *testing.T) {
	// The `aliases` scenario, with its aliases in the configuration.
	client, _ := project(t, scenarios[1])
	ctx := client.Context()
	available := laravellocales.Available(ctx, true)
	if !slices.Contains(available, "de-CH") || slices.Contains(available, "de_CH") {
		t.Errorf("Available gives %q, want de-CH for de_CH", available)
	}
	if got, ok := laravellocales.ToAlias(ctx, "de_CH"); !ok || got != "de-CH" {
		t.Errorf("ToAlias of de_CH gives %q, %v", got, ok)
	}
	if got, ok := laravellocales.FromAlias(ctx, "de-CH"); !ok || got != "de_CH" {
		t.Errorf("FromAlias of de-CH gives %q, %v", got, ok)
	}
	if !laravellocales.IsAvailable(ctx, "de-CH") {
		t.Error("de-CH isn't available as the alias of de_CH")
	}
	if got, err := laravellocales.Info(ctx, "de-CH"); err != nil || got.Code != "de_CH" || got.Alias != "de-CH" {
		t.Errorf("Info of de-CH gives %v, %v", got, err)
	}

	// An application sets its aliases in code, here on the `installed` project.
	root := t.TempDir()
	makeEntries(t, filepath.Join(root, "lang"), scenarios[0].entries)
	client = laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
			cfg.Aliases = locales.Aliases{{Canonical: "en", Alias: "en-US"}}
		})},
	}, laraveltest.Env(map[string]string{"APP_BASE_PATH": root, "APP_LOCALE": "fr", "APP_FALLBACK_LOCALE": "de"}))
	ctx = client.Context()
	if got := laravellocales.Current(ctx, true); got != "fr" {
		t.Errorf("Current gives %q, want fr", got)
	}
	if got, ok := laravellocales.ToAlias(ctx, "en"); !ok || got != "en-US" {
		t.Errorf("ToAlias of en gives %q, %v", got, ok)
	}
	if got, ok := laravellocales.FromAlias(ctx, "en-US"); !ok || got != "en" {
		t.Errorf("FromAlias of en-US gives %q, %v", got, ok)
	}
	if installed := laravellocales.Installed(ctx, true); !slices.Contains(installed, "en-US") {
		t.Errorf("Installed gives %q, want en-US", installed)
	}
	if available = laravellocales.Available(ctx, true); !slices.Contains(available, "en-US") || slices.Contains(available, "en") {
		t.Errorf("Available gives %q, want en-US for en", available)
	}
}

// PHP's lang_path() is resources/lang when that directory exists, and lang in the base path
// otherwise; a directory set in code is read wherever it is.
func TestTheLanguageDirectoryDefaultsLikePHP(t *testing.T) {
	both := t.TempDir()
	makeEntries(t, filepath.Join(both, "resources", "lang"), []string{"file:nl.json"})
	makeEntries(t, filepath.Join(both, "lang"), []string{"file:sv.json"})
	ctx := application(t, both, laravel.Options{}).Context()
	if got := laravellocales.From(ctx).Application().LangPath; got != filepath.Join(both, "resources", "lang") {
		t.Errorf("the language directory is %q, want resources/lang", got)
	}
	// nl comes from resources/lang; sv sits in the other directory, which PHP doesn't read either.
	if got, want := laravellocales.Installed(ctx, false), []string{"en", "nl"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q", got, want)
	}

	only := t.TempDir()
	makeEntries(t, filepath.Join(only, "lang"), []string{"file:sv.json"})
	ctx = application(t, only, laravel.Options{}).Context()
	if got := laravellocales.From(ctx).Application().LangPath; got != filepath.Join(only, "lang") {
		t.Errorf("the language directory is %q, want lang", got)
	}
	if got, want := laravellocales.Installed(ctx, false), []string{"en", "sv"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q", got, want)
	}

	elsewhere := t.TempDir()
	makeEntries(t, filepath.Join(elsewhere, "lang"), []string{"file:nl.json"})
	ctx = application(t, only, laravel.Options{
		Packages: []laravel.Package{laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
			cfg.LangPath = filepath.Join(elsewhere, "lang")
		})},
	}).Context()
	if got, want := laravellocales.Installed(ctx, false), []string{"en", "nl"}; !slices.Equal(got, want) {
		t.Errorf("Installed gives %q, want %q from the configured directory", got, want)
	}
}

// PHP throws a SourcePathException for an entry of the language directory that leads out of the
// project; the port leaves the entry out, so nothing outside the base path is read.
func TestALinkOutOfTheProjectIsLeftOut(t *testing.T) {
	client, root := project(t, scenarios[0])
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "ja.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "lang", "vendor", "linked")); err != nil {
		t.Skipf("links aren't available: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "ja.json"), filepath.Join(root, "lang", "ko.json")); err != nil {
		t.Fatal(err)
	}
	installed := laravellocales.Installed(client.Context(), false)
	if !slices.Contains(installed, "nl") {
		t.Errorf("the package inside the project doesn't count: %q", installed)
	}
	if slices.Contains(installed, "ja") || slices.Contains(installed, "ko") {
		t.Errorf("a link out of the project counts: %q", installed)
	}
}

// The language directory the package finds itself is held to the application's base path, as
// PHP holds it there: one that is a link out of it gives no installed locale, so it can't make
// a request's locale. A directory set in code is read wherever it is.
func TestTheLanguageDirectoryIsHeldToTheApplication(t *testing.T) {
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "fr.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, found := range []string{"resources/lang", "lang"} {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(found)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(root, found)); err != nil {
			t.Skipf("links aren't available: %v", err)
		}
		ctx := application(t, root, laravel.Options{}).Context()
		if got, want := laravellocales.Installed(ctx, false), []string{"en"}; !slices.Equal(got, want) {
			t.Errorf("%s as a link out of the application: Installed gives %q, want %q", found, got, want)
		}
		if _, switched, err := laravellocales.Set(ctx, "fr"); switched || err != nil {
			t.Errorf("%s as a link out of the application: Set of fr switched %v with %v", found, switched, err)
		}

		// The same directory, set in code, is read.
		configured := application(t, root, laravel.Options{
			Packages: []laravel.Package{laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
				cfg.LangPath = filepath.Join(root, found)
			})},
		}).Context()
		if got, want := laravellocales.Installed(configured, false), []string{"en", "fr"}; !slices.Equal(got, want) {
			t.Errorf("%s set in code: Installed gives %q, want %q", found, got, want)
		}
	}
}

// A language directory set in code inside the application follows the rule of the directory the
// package finds, however the path is spelled: an entry that leads to another file or directory of
// the application counts, as it does in PHP 8.5.12, which lists da, en, fr and ja for each of
// these spellings. With the link out of the application PHP refuses the whole list; the port
// leaves that entry out.
func TestALanguageDirectorySetInCodeInsideTheApplicationFollowsIt(t *testing.T) {
	root := t.TempDir()
	custom := filepath.Join(root, "custom")
	makeEntries(t, custom, []string{"file:en.json", "file:fr.json"})
	makeEntries(t, filepath.Join(root, "other"), []string{"file:da.json"})
	if err := os.WriteFile(filepath.Join(root, "ja.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "sv.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, link := range [][2]string{
		{filepath.Join(custom, "ja.json"), filepath.Join(root, "ja.json")},
		{filepath.Join(custom, "da"), filepath.Join(root, "other")},
		{filepath.Join(custom, "sv.json"), filepath.Join(outside, "sv.json")},
	} {
		if err := os.Symlink(link[1], link[0]); err != nil {
			t.Skipf("links aren't available: %v", err)
		}
	}
	t.Chdir(root)

	for _, spelled := range []string{custom, "custom", "./custom/"} {
		ctx := application(t, root, laravel.Options{
			Packages: []laravel.Package{laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
				cfg.LangPath = spelled
			})},
		}).Context()
		if got, want := laravellocales.Installed(ctx, false), []string{"da", "en", "fr", "ja"}; !slices.Equal(got, want) {
			t.Errorf("%q set in code: Installed gives %q, want %q", spelled, got, want)
		}
	}
}

// Set changes the locale of the context it is given, the listeners hear of it with the new
// locale, and the next context starts with APP_LOCALE again.
func TestSetChangesTheLocaleOfTheContext(t *testing.T) {
	var mu sync.Mutex
	var events []laravellocales.LocaleUpdated
	var heard []string
	client, _ := project(t, scenarios[0], laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = []laravel.Listener{laravel.Listen(func(ctx context.Context, event laravellocales.LocaleUpdated) error {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, event)
			heard = append(heard, laravellocales.Current(ctx, true))
			return nil
		})}
	}))

	request := client.Context()
	next, switched, err := laravellocales.Set(request, "en")
	if lang.Locale(next) != "en" || lang.Locale(request) != "fr" {
		t.Fatal("locale switch escaped the returned context")
	}
	if got := laravellocales.Current(lang.WithLocale(next, "fr"), false); got != "fr" {
		t.Fatalf("framework switch = %q", got)
	}
	if !switched || err != nil {
		t.Fatalf("Set of en switched %v with %v", switched, err)
	}
	if got := laravellocales.Current(next, false); got != "en" {
		t.Errorf("Current gives %q on the context Set returned, want en", got)
	}
	if got := laravellocales.Current(request, false); got != "fr" {
		t.Errorf("Current gives %q on the context Set was given, want fr", got)
	}
	if got := laravellocales.Current(client.Context(), false); got != "fr" {
		t.Errorf("the next context starts with %q, want fr from APP_LOCALE", got)
	}
	want := []laravellocales.LocaleUpdated{{Locale: "en", PreviousLocale: "fr"}}
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(events, want) || !slices.Equal(heard, []string{"en"}) {
		t.Errorf("the listeners heard %v and read %q, want %v and en", events, heard, want)
	}
}

// PHP dispatches LocaleUpdated also when the locale is set to the one it already was, and
// nothing happens for a locale that isn't installed.
func TestSetOfTheCurrentLocaleAndOfAnUninstalledOne(t *testing.T) {
	var mu sync.Mutex
	var events []laravellocales.LocaleUpdated
	client, _ := project(t, scenarios[0], laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = []laravel.Listener{laravel.Listen(func(_ context.Context, event laravellocales.LocaleUpdated) error {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, event)
			return nil
		})}
	}))
	ctx := client.Context()
	if _, switched, err := laravellocales.Set(ctx, "fr"); !switched || err != nil {
		t.Fatalf("Set of the current locale switched %v with %v", switched, err)
	}
	if _, switched, err := laravellocales.Set(ctx, "xx"); switched || err != nil {
		t.Errorf("Set of a locale without translations switched %v with %v", switched, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if want := []laravellocales.LocaleUpdated{{Locale: "fr", PreviousLocale: "fr"}}; !slices.Equal(events, want) {
		t.Errorf("the listener heard %v, want %v", events, want)
	}
}

// An alias is accepted by Set, and the locale is set by its canonical code.
func TestSetTakesAnAlias(t *testing.T) {
	client, _ := project(t, scenarios[1])
	next, switched, err := laravellocales.Set(client.Context(), "pt-br")
	if !switched || err != nil {
		t.Fatalf("Set of pt-br switched %v with %v", switched, err)
	}
	if got := laravellocales.Current(next, false); got != "pt_BR" {
		t.Errorf("Current gives %q, want the canonical pt_BR", got)
	}
	if got := laravellocales.Current(next, true); got != "pt-br" {
		t.Errorf("Current by alias gives %q, want pt-br", got)
	}
}

// A listener that fails doesn't undo the locale: its error comes back from Set.
func TestAFailingListenerIsReported(t *testing.T) {
	boom := errors.New("the listener failed")
	client, _ := project(t, scenarios[0], laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = []laravel.Listener{laravel.Listen(func(context.Context, laravellocales.LocaleUpdated) error {
			return boom
		})}
	}))
	next, switched, err := laravellocales.Set(client.Context(), "en")
	if !switched || !errors.Is(err, boom) {
		t.Errorf("Set switched %v with %v, want the listener's error", switched, err)
	}
	if got := laravellocales.Current(next, false); got != "en" {
		t.Errorf("Current gives %q, want en: the locale was set before the listener failed", got)
	}
}

// fromSession is a middleware that sets the request's locale from the visitor's choice in the
// session.
type fromSession struct{}

func (fromSession) Handle(r *web.Request, next web.Next) *web.Response {
	locale, ok := r.Session().Value[string]("settings.locale")
	if !ok {
		return next(r)
	}
	ctx, _, err := laravellocales.Set(r, locale)
	if err != nil {
		return web.Fail(err)
	}
	return next(r.WithContext(ctx))
}

// A request's locale comes from APP_LOCALE and from the middleware that sets it, and the next
// request starts over.
func TestAMiddlewareSetsTheLocaleOfItsRequest(t *testing.T) {
	root := t.TempDir()
	makeEntries(t, filepath.Join(root, "lang"), []string{"file:de.json"})
	routes := laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Get("/locale", func(r *web.Request) *web.Response {
			return web.Text(laravellocales.Current(r, true))
		}).Middleware(fromSession{})
	}}
	client := application(t, root, laravel.Options{Routes: routes})

	client.Get("/locale").AssertOK().AssertSee("en")
	client.WithSession(map[string]any{"settings.locale": "de"}).Get("/locale").AssertOK().AssertSee("de")
	// A locale without translations isn't installed, so the middleware changes nothing.
	client.WithSession(map[string]any{"settings.locale": "xx"}).Get("/locale").AssertOK().AssertSee("en")
	client.Get("/locale").AssertOK().AssertSee("en")
}

// An application that sets neither APP_LOCALE nor APP_FALLBACK_LOCALE has en as its locale and as
// its fallback locale, as a Laravel application has through its config/app.php.
func TestTheLocaleDefaultsToEnglish(t *testing.T) {
	root := t.TempDir()
	makeEntries(t, filepath.Join(root, "lang"), []string{"file:en.json", "file:fr.json"})
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{laravellocales.New()}},
		laraveltest.Env(map[string]string{"APP_BASE_PATH": root}))
	ctx := client.Context()
	for _, answer := range []struct {
		name string
		got  string
	}{{"Current", laravellocales.Current(ctx, false)}, {"Fallback", laravellocales.Fallback(ctx, false)}} {
		if answer.got != "en" {
			t.Errorf("%s gives %q without APP_LOCALE, want en", answer.name, answer.got)
		}
	}
}

// The helpers read the service from the application's context: outside it they panic, as every
// helper of the framework does.
func TestTheHelpersNeedTheApplication(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(fmt.Sprint(r), "doesn't carry") {
			t.Errorf("Current outside the application gives %v, want a panic that says the context doesn't carry the application", r)
		}
	}()
	laravellocales.Current(context.Background(), true)
}

// setQueryLocale changes only the request carrying a locale parameter.
func setQueryLocale(r *web.Request, next web.Next) *web.Response {
	locale := r.URL.Query().Get("locale")
	if locale == "" {
		return next(r)
	}
	ctx, _, err := laravellocales.Set(r, locale)
	if err != nil {
		return web.Fail(err)
	}
	return next(r.WithContext(ctx))
}

func TestAbortUsesTheRequestLocale(t *testing.T) {
	root := t.TempDir()
	makeEntries(t, filepath.Join(root, "lang"), []string{"file:fr.json"})
	var notFound web.Handler = func(r *web.Request) *web.Response {
		return laravellocales.Abort(r, http.StatusNotFound)
	}
	routes := laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Get("/missing", notFound).Middleware(web.MiddlewareFunc(setQueryLocale))
		route.Get("/forbidden", func(r *web.Request) *web.Response {
			return laravellocales.Abort(r, http.StatusForbidden)
		}).Middleware(web.MiddlewareFunc(setQueryLocale))
	}}
	client := application(t, root, laravel.Options{Routes: routes})
	client.GetJSON("/missing?locale=fr").AssertStatus(http.StatusNotFound).AssertJSONPath("message", "Non trouvé")
	client.Get("/missing?locale=fr").AssertStatus(http.StatusNotFound).AssertSee("Not Found").AssertDontSee("Non trouvé")
	client.Get("/forbidden?locale=fr").AssertStatus(http.StatusForbidden).AssertSee("Interdit")
	client.GetJSON("/missing").AssertStatus(http.StatusNotFound).AssertJSONPath("message", "Not Found")
}

type localizedForm struct {
	Email string `json:"email"`
	Note  string `json:"note"`
}

func (f *localizedForm) Rules(r *web.Request) (validation.Rules, error) {
	emailRequired := rule.Required
	if laravellocales.Current(r, false) == "fr" {
		emailRequired = rule.Required.Message("Le champ :attribute est obligatoire.")
	}
	return validation.For(f,
		rule.Field(&f.Email, emailRequired).Label(laravellocales.AttributeLabel(r, "email")),
		rule.Field(&f.Note, rule.Required).Label(laravellocales.AttributeLabel(r, "custom_note_label")),
	), nil
}

func TestValidationUsesTheRequestLocaleForLabels(t *testing.T) {
	root := t.TempDir()
	makeEntries(t, filepath.Join(root, "lang"), []string{"file:fr.json"})
	routes := laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Post("/contact", func(r *web.Request) *web.Response {
			if _, err := r.Validate[localizedForm](); err != nil {
				return web.Fail(err)
			}
			return web.Text("Saved")
		}).Middleware(web.MiddlewareFunc(setQueryLocale))
	}}
	client := application(t, root, laravel.Options{Routes: routes})
	client.PostJSON("/contact?locale=fr", map[string]any{}).AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.email", []string{"Le champ e-mail est obligatoire."}).
		AssertJSONPath("errors.note", []string{"The note field is required."})
	client.PostJSON("/contact", map[string]any{}).AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.email", []string{"The email field is required."})
}

func TestDataHelpersUseTheCanonicalLocaleAndApplicationFallback(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravellocales.New(func(cfg *laravellocales.Config, _ *config.Env) {
			cfg.Aliases = locales.Aliases{{Canonical: "fr", Alias: "fr-FR"}}
		})},
	}, laraveltest.Env(map[string]string{
		"APP_BASE_PATH": t.TempDir(), "APP_LOCALE": "invalid", "APP_FALLBACK_LOCALE": "fr-FR",
	}))
	ctx := client.Context()
	code, codeOK := laravellocales.HTTPStatus(ctx, 404)
	key, keyOK := laravellocales.HTTPStatusKey(ctx, "0")
	message, messageOK := laravellocales.HTTPStatusMessage(ctx, "Not Found")
	label, labelOK := laravellocales.Attribute(ctx, "email")
	for _, check := range []struct {
		name, got, want string
		ok              bool
	}{
		{"HTTPStatus", code, "Non trouvé", codeOK},
		{"HTTPStatusKey", key, "Erreur inconnue", keyOK},
		{"HTTPStatusMessage", message, "Non trouvé", messageOK},
		{"Attribute", label, "e-mail", labelOK},
	} {
		if !check.ok || check.got != check.want {
			t.Errorf("%s = %q, %t, want %q, true", check.name, check.got, check.ok, check.want)
		}
	}
	if got := laravellocales.HTTPStatusOrUnknown(ctx, 999); got != "Erreur inconnue" {
		t.Errorf("unknown status = %q", got)
	}
	if got := laravellocales.HTTPStatuses(ctx); len(got) != 78 || got[0].Value != "Erreur inconnue" {
		t.Errorf("unexpected statuses: %v", got)
	}
	if got := laravellocales.HTTPStatusMessages(ctx); len(got) != 76 || got[0].Value != "Un dépassement de délai s'est produit" {
		t.Errorf("unexpected messages: %v", got)
	}
	if got := laravellocales.Attributes(ctx); len(got) != 127 || got[0].Value != "adresse" {
		t.Errorf("unexpected attributes: %v", got)
	}
}
