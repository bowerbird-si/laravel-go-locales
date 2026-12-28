# 0006: Fold `httpstatuses` and `attributes` into `laravel-go-locales`

## Context

In Laravel-Lang v20, `laravel-lang/http-statuses` and `laravel-lang/attributes` are MIT-licensed,
data-only translation packs whose English source manifests (`source/http-statuses.php`,
`source/http-statuses.json`, `source/validation.php`) are translated from the shared 129-locale
dictionaries in `laravel-lang/library` (`locales/<locale>/default.json`).

Rather than publishing two separate tiny Go modules, the family belongs in `laravel-go-locales`
alongside `locales` and `laravellocales`.

## Decision

1. **Two framework-free subpackages (`httpstatuses` and `attributes`).**
   Each subpackage imports the Go standard library only and embeds only its own compressed data
   bundle (`httpstatuses/data/http-statuses.json.gz` and `attributes/data/attributes.json.gz`) plus
   its `PROVENANCE.json`. Callers that import `locales` alone pay zero binary-size cost for HTTP
   status or attribute tables, and callers that need only one data set import only that subpackage.

2. **Compact shared-phrase representation for HTTP statuses.**
   Every value in `source/http-statuses.php` (78 keys) is one of the 76 English phrases in
   `source/http-statuses.json`, and `laravel-lang/publisher` translates both through the same
   `locales/<locale>/default.json` lookup (`$library[$english] ?? $english`). The bundle stores
   the 78 `(key, englishPhrase)` pairs, the 76 ordered `message_keys`, and one 76-element slice per
   locale, keeping `httpstatuses.Get`/`Code` and `httpstatuses.Message` consistent while storing
   each translated phrase once per locale.

3. **Explicit fallback to English (`en`).**
   An empty or unknown locale falls back to `DefaultLocale` (`"en"`). An unknown key or status code
   returns `("", false)` (or the locale's `"unknownError"` phrase via `CodeOrUnknown`).

4. **Laravel for Go adapter (`laravellocales`) and framework hook boundaries.**
   `laravellocales` adds context-aware helpers (`HTTPStatus`, `HTTPStatusOrUnknown`,
   `HTTPStatusKey`, `HTTPStatusMessage`, `HTTPStatuses`, `HTTPStatusMessages`, `Abort`,
   `Attribute`, `AttributeLabel`, `Attributes`) that resolve the request's current canonical locale
   (including aliases and fallback) through `From(ctx).Current(ctx, false)`.
   - `go.laravel.com` v0.3.0 has no global validation attribute resolver hook; callers pass
     `laravellocales.AttributeLabel(r, "email")` to `rule.Field(...).Label(...)` inside
     `Rules(r *web.Request)` (an empty string lets `go.laravel.com/validation` fall back to its
     default label).
   - `go.laravel.com` v0.3.0 hardcodes English HTTP reason phrases in `internal/reason.Phrase` for
     non-403 HTML error pages; `laravellocales.Abort(r, status)` sets the localized message on
     `web.Abortf` (used by JSON responses and 403 HTML pages), while localized HTML error pages
     require a custom error view or `web.Errors.Render`.

## Consequences

- `httpstatuses` and `attributes` build and pass tests on 32-bit `GOARCH=386` and without
  `go.laravel.com`.
- `internal/gen` verifies all five pinned Git commits and MIT licences before generating any file,
  and `-check` verifies byte-for-byte reproducibility.
- Any upstream re-pin updates `internal/gen/translations.go`, regenerates the bundles, and updates
  the shared parity fixtures from `laravel-rust-locales`.

## Note (2026-12-28)

Laravel for Go v0.5.0 added `go.laravel.com/lang`, and `go.laravel.com/validation` translates
default field labels through it. In `go.laravel.com` v0.7.0, there is still no Go validation
attribute resolver callback hook, and non-403 HTML error pages still render English phrases from
`internal/reason.Phrase`. `laravel-go-locales` v0.5.0 does not register translations with
`go.laravel.com/lang` yet.
