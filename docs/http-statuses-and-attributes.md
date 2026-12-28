# HTTP statuses and validation attributes

This page covers localized HTTP status messages from the `httpstatuses` package, validation field labels from the `attributes` package, and their helpers in `laravellocales`.

Both subpackages import the Go standard library only and embed their own compressed data tables, so
importing one never embeds the other and never requires `go.laravel.com`.

## HTTP status messages (`httpstatuses`)

`httpstatuses` mirrors `laravel-lang/http-statuses` and its 129-locale dictionaries from
`laravel-lang/library`. It holds the 78 keys of PHP's `http-statuses.php` (`unknownError`, `0`,
and status codes `100` through `599`) and the 76 English phrases of `http-statuses.json`.

```go
// Look up by numeric status code or by PHP status key.
notFound, _ := httpstatuses.Code("fr", 404)
unknown := httpstatuses.CodeOrUnknown("fr", 999)
teapot, _ := httpstatuses.Get("de", "418")

// Look up by English phrase (PHP's http-statuses.json).
phrase, _ := httpstatuses.Message("nl", "Too Many Requests")

// Unknown or empty locales fall back to English ("en").
fallback, _ := httpstatuses.Code("zz", 404)
```

In French, `notFound` is `"Non trouvé"`, `unknown` is `"Erreur inconnue"`, and `fallback` is
`"Not Found"`.

| Function | What it returns |
| --- | --- |
| `httpstatuses.Code(locale, status)` | Translated message for numeric HTTP status `status`, or `("", false)` for negative or unknown codes. |
| `httpstatuses.CodeOrUnknown(locale, status)` | Translated message for `status`, or the locale's `"unknownError"` text when `status` is unknown. |
| `httpstatuses.Get(locale, key)` | Translated message for a `http-statuses.php` key (`"404"`, `"0"`, `"unknownError"`), or `("", false)` if unknown. |
| `httpstatuses.Message(locale, phrase)` | Translated message for a `http-statuses.json` English phrase (`"Not Found"`), or `("", false)` if unknown. |
| `httpstatuses.All(locale)` | All 78 `Entry{Key, Value}` items in PHP's published `http-statuses.php` `ksort()` order (`"0"`, `"100"` to `"599"`, `"unknownError"`). |
| `httpstatuses.Messages(locale)` | All 76 `Entry{Key, Value}` items in PHP's published `{locale}.json` `ksort()` order. |
| `httpstatuses.Locales()` / `HasLocale(locale)` | Sorted list of all 129 canonical locales, and exact case-sensitive membership test. |
| `httpstatuses.Keys()` / `MessageKeys()` | All 78 status keys and 76 English phrases in published `ksort()` order. |

Every lookup resolves an empty or unknown locale to `httpstatuses.DefaultLocale` (`"en"`). `HasLocale`
checks canonical codes strictly: `"pt_BR"` matches, `"pt-br"` does not.

## Validation attribute labels (`attributes`)

`attributes` mirrors `laravel-lang/attributes` (`source/validation.php`) and its 129-locale
dictionaries from `laravel-lang/library`. It holds 127 common form field names such as `email`,
`first_name`, `password_confirmation` and `postal_code`.

```go
// Look up a single field label, with English fallback for unknown locales.
email, _ := attributes.Get("fr", "email")
firstName, _ := attributes.Get("de", "first_name")
fallback, _ := attributes.Get("", "first_name")
```

`email` is `"e-mail"`, `firstName` is `"Vorname"`, and `fallback` is `"first name"`.

| Function | What it returns |
| --- | --- |
| `attributes.Get(locale, key)` | Localized label for `key`, or `("", false)` when `key` is not in the dataset. |
| `attributes.All(locale)` | All 127 `Entry{Key, Value}` items in PHP's `validation.php` order. |
| `attributes.Locales()` / `HasLocale(locale)` | Sorted list of all 129 canonical locales, and exact case-sensitive membership test. |
| `attributes.Keys()` | All 127 attribute keys in PHP's source order. |

An empty or unknown locale falls back to `attributes.DefaultLocale` (`"en"`).

## Using both in Laravel for Go (`laravellocales`)

Inside a Laravel for Go application, `laravellocales` reads the request's current canonical locale
from `ctx` (resolving configured aliases and `APP_FALLBACK_LOCALE` automatically):

```go
message, _ := laravellocales.HTTPStatus(ctx, 404)
label := laravellocales.AttributeLabel(ctx, "first_name")
```

Available helpers on `laravellocales`:

- `HTTPStatus(ctx, status)`, `HTTPStatusOrUnknown(ctx, status)`, `HTTPStatusKey(ctx, key)`,
  `HTTPStatusMessage(ctx, phrase)`, `HTTPStatuses(ctx)`, `HTTPStatusMessages(ctx)`
- `Abort(ctx, status)` — returns `web.Abortf(status, "%s", laravellocales.HTTPStatusOrUnknown(ctx, status))`
- `Attribute(ctx, key)`, `AttributeLabel(ctx, key)`, `Attributes(ctx)`

### Wiring into validation and HTTP errors

`go.laravel.com` v0.7.0 has no Go validation attribute resolver hook (its validator translates
default labels through `go.laravel.com/lang`, which this package does not register with) and no
locale-aware HTTP reason phrase hook, so two manual steps apply when wiring these labels into
framework responses:

1. **Validation field labels.** Implement `Rules(r *web.Request) (validation.Rules, error)` on your
   form struct and pass `laravellocales.AttributeLabel(r, "<key>")` to `.Label(...)`:

   ```go
   func (f *SignupForm) Rules(r *web.Request) (validation.Rules, error) {
       return validation.For(f,
           rule.Field(&f.Email, rule.Required, rule.Email).Label(laravellocales.AttributeLabel(r, "email")),
       ), nil
   }
   ```

   When a key is not in `attributes`, `AttributeLabel` returns `""`, which tells
   `go.laravel.com/validation` to keep its own default field label.

2. **HTTP error responses.** Returning `laravellocales.Abort(r, http.StatusNotFound)` puts the
   localized status message in JSON error responses (`{"message": "Non trouvé"}`) and on 403 HTML
   error pages. For other HTML error pages (such as 404 or 500), `go.laravel.com/web` renders its
   built-in English reason phrases unless you provide custom error views or a `web.Errors.Render`
   handler that calls `laravellocales.HTTPStatusOrUnknown(r, web.StatusOf(err))`.

See [Cookbook](cookbook.md) for complete end-to-end recipes.
