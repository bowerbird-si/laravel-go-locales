package attributes_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-locales/attributes"
)

func ExampleGet() {
	label, _ := attributes.Get("fr", "first_name")
	fmt.Println(label)
	// Output: prénom
}

func ExampleAll() {
	for _, label := range attributes.All("fr")[:2] {
		fmt.Println(label.Key, label.Value)
	}
	// Output:
	// address adresse
	// affiliate_url URL d'affiliation
}
