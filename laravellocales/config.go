package laravellocales

import (
	"os"
	"path/filepath"

	"github.com/bowerbird-si/laravel-go-locales"
	"go.laravel.com/config"
)

// Config is the package's settings. [New] reads them from the environment; each function given to
// New then changes them in code.
//
// PHP: `locale` and `fallback_locale` in config/app.php, and `aliases` in
// config/localization_main.php.
type Config struct {
	// Locale is the application's locale, as it is configured (APP_LOCALE, en when it isn't
	// set). PHP: app.locale.
	Locale string
	// FallbackLocale is the application's fallback locale (APP_FALLBACK_LOCALE, en when it isn't
	// set). PHP: app.fallback_locale.
	FallbackLocale string
	// LangPath is the directory of the application's translations, which says which locales are
	// installed. Empty, the default, is PHP's lang_path(): resources/lang when that directory
	// exists in the application's base path, and lang in the base path otherwise. It is set in
	// code, never read from the environment.
	LangPath string
	// Aliases map canonical codes to the names the application uses for them. PHP:
	// localization_main.aliases, empty by default. It is set in code, never read from the
	// environment.
	Aliases locales.Aliases
}

// defaultLocale is what PHP's config/app.php falls back to.
const defaultLocale = "en"

// read reads the settings that come from the environment.
func (c *Config) read(env *config.Env) {
	c.Locale = env.String("APP_LOCALE", defaultLocale)
	c.FallbackLocale = env.String("APP_FALLBACK_LOCALE", defaultLocale)
}

// langPath is the language directory the service reads: the configured one, or PHP's lang_path()
// for an application whose base path is base.
func (c Config) langPath(base string) string {
	if c.LangPath != "" {
		return c.LangPath
	}
	return defaultLangPath(base)
}

// defaultLangPath is PHP's lang_path(): resources/lang when that directory exists, and lang in
// the base path otherwise.
func defaultLangPath(base string) string {
	resources := filepath.Join(base, "resources", "lang")
	if info, err := os.Stat(resources); err == nil && info.IsDir() {
		return resources
	}
	return filepath.Join(base, "lang")
}
