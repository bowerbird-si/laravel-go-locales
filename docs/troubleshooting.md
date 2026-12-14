# Troubleshooting

Each entry is a symptom, its cause and its fix.

## `Set` does nothing

**Symptom:** `laravellocales.Set(ctx, "fr")` returns false, and `Current` hasn't changed.

**Cause:** the locale isn't installed. `Set` changes the locale only when translations of it are in
the language directory, or it is the current or the fallback locale.

**Fix:** add `lang/fr` or `lang/fr.json`, check with `laravellocales.IsInstalled(ctx, "fr")`, or
set `APP_LOCALE`. See [The language directory](configuration.md#the-language-directory).

## The locale is back to `APP_LOCALE` in the next request

**Symptom:** after `Set`, the next request gives the configured locale again.

**Cause:** the locale lasts for the context that `Set` returned. A Go server answers many requests
at once, so the package keeps one locale per context, where PHP has one per process.

**Fix:** that is by design. Store the visitor's choice in the session and call `Set` in a
middleware on every request. See [Switch the language of a request](cookbook.md#switch-the-language-of-a-request).

## A handler still reads the old locale after `Set`

**Symptom:** `Set` returned true, but `Current` gives the old locale further on.

**Cause:** the locale is on the context `Set` returned, not on the context it was given.

**Fix:** pass the returned context on, as the middleware of the cookbook does with
`r.WithContext(ctx)`.

## A file in `lang` doesn't count as installed

**Symptom:** `Installed` leaves out a locale whose file is in the language directory.

**Cause:** one of five things. The name starts with a dot. The name isn't a canonical code or an
alias of one, as `fr-FR` is not when the alias wasn't configured. The file is deeper than the
service reads: only entries directly in the directory and `*.json` files one level below `vendor`
count. The entry leads out of the project's base path, a link included. Or the language directory
itself is a link out of the base path, which leaves nothing in it installed.

**Fix:** rename the entry to the code or to a configured alias, move it, or keep it inside the
base path. To keep the translations outside the project, set `LangPath` in code: such a directory
is read wherever it is. The name without its last extension counts, so `fr.json.bak` gives
`fr.json`, which is no locale.

## `Info` fails with `Unknown locale`

**Symptom:** `laravellocales.Info(ctx, "de-DE")` gives `Unknown locale: de-DE`.

**Cause:** `de-DE` is neither a canonical code nor one of the application's aliases. Codes are
case-sensitive: `de_DE` and `DE` aren't locales either.

**Fix:** use the canonical code `de`, or add the alias to `laravellocales.Config`:
`locales.Aliases{{Canonical: "de", Alias: "de-DE"}}`. See [Aliases](configuration.md#aliases).

## `Info` fails with `invalid argument`

**Symptom:** `Info` gives `invalid argument: a locale is a string, a Locale or a LocaleData, not
int`.

**Cause:** the argument is a value of another type, as PHP's methods throw a `TypeError` for one.

**Fix:** pass a string, a `locales.Locale` or a `locales.LocaleData`. `locales.AcceptsInput`
says whether a value is one, before the call.

## The helpers panic outside the application

**Symptom:** `laravellocales.Current(ctx, true)` panics with a message that says the context
doesn't carry the application.

**Cause:** the helpers read the service from the application on the context, and the call ran with
a context that has none: `context.Background()`, or a context made before the application started.

**Fix:** pass the request, or the ctx that a handler, job, listener or command received. Outside
an application altogether, use the root package with a `locales.Application` of its own; see
[Without Laravel for Go](cookbook.md#without-laravel-for-go).

## `httpstatuses` or `attributes` returns English for a configured alias

**Symptom:** `httpstatuses.Code("fr-FR", 404)` or `attributes.Get("fr-FR", "email")` returns the
English string instead of French.

**Cause:** the framework-free `httpstatuses` and `attributes` packages accept canonical
Laravel-Lang codes only (such as `"fr"` or `"pt_BR"`) and fall back to `"en"` for unknown codes.
Application aliases live in `locales.Service` / `laravellocales`.

**Fix:** inside Laravel for Go, call `laravellocales.HTTPStatus(ctx, 404)` and
`laravellocales.Attribute(ctx, "email")`, which resolve aliases automatically. Outside Laravel,
pass the canonical code from `service.Current(ctx, false)` or `service.FromAlias(ctx, alias)`.

## HTML error pages still show English after `laravellocales.Abort`

**Symptom:** `laravellocales.Abort(r, http.StatusNotFound)` returns French JSON
(`{"message":"Non trouvé"}`), but a browser HTML request still renders `"404 Not Found"`.

**Cause:** `go.laravel.com/web` renders `Error.Message` on JSON responses and 403 HTML pages, but
uses its internal English reason phrases on all other built-in HTML error pages.

**Fix:** provide custom error views or register a `web.Errors.Render` handler that looks up the
localized status phrase with `laravellocales.HTTPStatusOrUnknown(r, web.StatusOf(err))`.
