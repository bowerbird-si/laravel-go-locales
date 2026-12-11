package laravellocales

import (
	"context"

	"github.com/bowerbird-si/laravel-go-locales"
	"go.laravel.com/event"
)

// LocaleUpdated is the event [Set] dispatches once it set the locale. PHP:
// Illuminate\Foundation\Events\LocaleUpdated, which app()->setLocale() dispatches.
//
// Listen for it with laravel.Listen, as for any event of Laravel for Go:
//
//	laravel.Listen(func(ctx context.Context, e laravellocales.LocaleUpdated) error {
//		slog.InfoContext(ctx, "Locale set.", "locale", e.Locale)
//		return nil
//	})
type LocaleUpdated struct {
	// Locale is the locale that was set: a canonical code.
	Locale string
	// PreviousLocale is the application's locale before, as it was configured or set.
	PreviousLocale string
}

// Set makes a locale the application's for the rest of ctx's request, job or command, when the
// locale is installed, and tells the [LocaleUpdated] listeners. PHP: Locales::set($locale).
//
// The context to pass on comes back: the locale is on it and nowhere else, so one request can't
// change what another reads. false says that nothing happened, because the locale isn't
// installed; an error comes from a listener, after the locale was set. The locale is set by its
// canonical code, also when it already was the application's.
func Set(ctx context.Context, locale locales.Arg) (context.Context, bool, error) {
	next, change := From(ctx).Set(ctx, locale)
	if change == nil {
		return ctx, false, nil
	}
	err := event.Dispatch(next, LocaleUpdated{Locale: change.Locale, PreviousLocale: change.Previous})
	return next, true, err
}
