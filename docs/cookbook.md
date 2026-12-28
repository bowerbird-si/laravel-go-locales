# Cookbook

Each recipe solves one task from start to finish. They assume the package is registered, as [Getting started](getting-started.md) shows.

## A language picker

**Goal:** show every installed locale under its native name, with the alias as the submitted value.

**Setup:** none beyond the package. The native name is what a reader recognises whatever the
current locale is.

```go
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
```

With `en.json` and `fr.json` in the language directory this prints `fr-FR Français` and
`en English`: the current and the fallback locale are always installed, because they are
protected.

**How it works:** `Data().Installed(ctx)` gives `LocaleData` values, each with `Code`, `Alias`,
`Native` and `Localized`. Use `Localized` instead of `Native` to name each language in the
visitor's language. `Data().Installed` and the other lists of `Data` return an error only where
PHP throws.

## Switch the language of a request

**Goal:** change the locale for the rest of a request, after a visitor picked a language.

**Setup:** the locale's translations have to be in the language directory, or the locale is the
current or the fallback one; otherwise it isn't installed and `Set` does nothing.

A middleware is the place: it reads the visitor's choice from the session and passes the request
on with the context `Set` returned.

```go
// fromSession sets the request's locale from the visitor's choice in the session.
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
```

```go
route.Get("/locale", func(r *web.Request) *web.Response {
	return web.Text(laravellocales.Current(r, true))
}).Middleware(fromSession{})
```

A handler behind it answers `en` without a choice in the session, `de` for a visitor whose session
holds `settings.locale: de` when `lang/de.json` exists, and `en` again for a choice that isn't
installed.

**How it works and pitfalls:**

- `Set` returns three values: the context to pass on, whether the locale was set, and the error of
  a listener. The context it was given still reads the old locale.
- `Set` also dispatches `LocaleUpdated` when the locale was already the application's, as PHP
  does. A listener receives the context that carries the new locale:

  ```go
  laravel.Listen(func(ctx context.Context, e laravellocales.LocaleUpdated) error {
  	slog.InfoContext(ctx, "Locale set.", "locale", e.Locale)
  	return nil
  })
  ```

- The locale lasts for the request, job or command that set it. To keep it for the next visit,
  store the visitor's choice in the session and set the locale in a middleware on every request.
- An alias is accepted: `Set(ctx, "fr-FR")` sets `fr` when that is its alias, and `Current`
  answers the alias.

## Names in the visitor's language

**Goal:** sort or group locales by their name in the current locale.

**Setup:** none. `Names` gives the lookups on the service's aliases.

```go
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
```

It prints `[Allemand Anglais Français]`.

**How it works:** `All` returns the 129 `LocaleData` values of one display locale. A direction
sorts by the localized name, and names that are equal keep the order of PHP's data, as its stable
sort does. To group by the first letter, take the first rune of `Localized`.

## Without Laravel for Go

**Goal:** use the same service in a program that doesn't run on the framework: a command-line tool,
a job worker, a test.

**Setup:** import the root package `locales` alone. It needs one thing from the program: where
the current locale, the fallback locale and the translations are. `Application` holds them.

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

It prints `fr en fr`, `true fr-FR` and `[en fr-FR] true`.

**How it works:** in the root package, `Set` changes the locale of the context it returns and
reports what changed, without an event: what follows the change is up to the caller.
`ProjectRoot` names the directory the entries of the language directory may lead to; when it is
empty, that is the language directory itself.

## Localize validation field labels

**Goal:** fill `:attribute` in `go.laravel.com/validation` error messages with the current locale's
label from `laravel-lang/attributes`.

**Setup:** implement `Rules(r *web.Request) (validation.Rules, error)` on the form struct so the
validation rules can read the request's locale.

```go
type signupForm struct {
	Email string `json:"email"`
}

func (f *signupForm) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required).Label(laravellocales.AttributeLabel(r, "email")),
	), nil
}
```

```go
route.Post("/signup", func(r *web.Request) *web.Response {
	if _, err := r.Validate[signupForm](); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
})
```

With `APP_LOCALE=fr`, a missing `email` field produces `"The e-mail field is required."` (verified
by `TestValidationUsesTheRequestLocaleForLabels` in `laravellocales/laravel_test.go`).

**How it works and pitfalls:**

- `go.laravel.com` v0.7.0 has no Go validation attribute resolver hook (its validator translates
  default labels through `go.laravel.com/lang`, which this package does not register with), so labels
  are attached per field with `.Label(...)`.
- `laravellocales.AttributeLabel(r, key)` resolves aliases and falls back to `APP_FALLBACK_LOCALE`
  or `"en"`. For a key outside the 127 bundled attributes, it returns `""`, which lets
  `go.laravel.com/validation` keep its own default field label.

## Localized HTTP status responses

**Goal:** return a JSON error response (or 403 HTML page) with the current locale's HTTP status
message from `laravel-lang/http-statuses`.

**Setup:** register `laravellocales.New()` and call `laravellocales.Abort(r, status)` in handlers.

```go
route.Get("/missing", func(r *web.Request) *web.Response {
	return laravellocales.Abort(r, http.StatusNotFound)
})
```

With `APP_LOCALE=fr` and `Accept: application/json`, `GET /missing` returns status 404 with
`{"message":"Non trouvé"}`.

**How it works and pitfalls:**

- `laravellocales.Abort(r, status)` calls `web.Abortf(status, "%s", laravellocales.HTTPStatusOrUnknown(r, status))`.
- For non-403 HTML error pages, `go.laravel.com/web` renders its internal English reason phrases
  instead of `Error.Message`. To localize HTML error pages for 404, 500 and other codes, register
  custom error views or a `web.Errors.Render` handler that formats
  `laravellocales.HTTPStatusOrUnknown(r, web.StatusOf(err))`.
