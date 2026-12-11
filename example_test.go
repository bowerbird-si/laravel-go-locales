package locales_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-locales"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(locales.Version != "")
	// Output: true
}
