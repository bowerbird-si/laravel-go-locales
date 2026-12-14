package laravellocales

import (
	"context"

	"github.com/bowerbird-si/laravel-go-locales/attributes"
	"github.com/bowerbird-si/laravel-go-locales/httpstatuses"
	"go.laravel.com/web"
)

// HTTPStatus returns the current locale's message for a numeric code and false
// for an unknown code. PHP: __('http-statuses.' . 404).
func HTTPStatus(ctx context.Context, status int) (string, bool) {
	return httpstatuses.Code(From(ctx).Current(ctx, false), status)
}

// HTTPStatusOrUnknown returns the current locale's message for a numeric code,
// or PHP's __('http-statuses.unknownError') when the code is unknown.
// For example, HTTPStatusOrUnknown(r, 999) gives "Erreur inconnue" in French.
func HTTPStatusOrUnknown(ctx context.Context, status int) string {
	return httpstatuses.CodeOrUnknown(From(ctx).Current(ctx, false), status)
}

// HTTPStatusKey returns the current locale's message for a PHP status key and
// false for an unknown key. PHP: __('http-statuses.unknownError').
func HTTPStatusKey(ctx context.Context, key string) (string, bool) {
	return httpstatuses.Get(From(ctx).Current(ctx, false), key)
}

// HTTPStatusMessage returns the current locale's message for an English phrase
// and false for an unknown phrase. PHP: __('Not Found').
func HTTPStatusMessage(ctx context.Context, phrase string) (string, bool) {
	return httpstatuses.Message(From(ctx).Current(ctx, false), phrase)
}

// HTTPStatuses returns the current locale's messages in PHP's http-statuses.php
// order. PHP: __('http-statuses').
func HTTPStatuses(ctx context.Context) []httpstatuses.Entry {
	return httpstatuses.All(From(ctx).Current(ctx, false))
}

// HTTPStatusMessages returns the current locale's messages in PHP's
// http-statuses.json order, beginning with "A Timeout Occurred".
func HTTPStatusMessages(ctx context.Context) []httpstatuses.Entry {
	return httpstatuses.Messages(From(ctx).Current(ctx, false))
}

// Abort returns a failed response with the current locale's status message.
// PHP: abort(404, __('http-statuses.404')). JSON error responses and 403 HTML
// pages show the localized message. Other HTML error pages use the English
// reason phrase built into go.laravel.com/web unless a custom error view or
// web.Errors.Render overrides it.
//
//	return laravellocales.Abort(r, http.StatusNotFound)
func Abort(ctx context.Context, status int) *web.Response {
	return web.Abortf(status, "%s", HTTPStatusOrUnknown(ctx, status))
}

// Attribute returns the current locale's validation label and false for an
// unknown key. PHP: __('validation.attributes.email').
func Attribute(ctx context.Context, key string) (string, bool) {
	return attributes.Get(From(ctx).Current(ctx, false), key)
}

// AttributeLabel returns the current locale's validation label, like PHP's
// __('validation.attributes.email'). An unknown key returns an empty string,
// which lets go.laravel.com/validation use its default field label.
//
//	rule.Field(&f.Email, rule.Required).Label(laravellocales.AttributeLabel(r, "email"))
func AttributeLabel(ctx context.Context, key string) string {
	value, _ := Attribute(ctx, key)
	return value
}

// Attributes returns the current locale's validation labels in PHP's source
// order. PHP: __('validation.attributes').
func Attributes(ctx context.Context) []attributes.Entry {
	return attributes.All(From(ctx).Current(ctx, false))
}
