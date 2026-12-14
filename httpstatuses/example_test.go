package httpstatuses_test

import (
	"fmt"
	"net/http"

	"github.com/bowerbird-si/laravel-go-locales/httpstatuses"
)

func ExampleCode() {
	message, _ := httpstatuses.Code("fr", http.StatusNotFound)
	fmt.Println(message)
	// Output: Non trouvé
}

func ExampleCodeOrUnknown() {
	fmt.Println(httpstatuses.CodeOrUnknown("fr", 999))
	// Output: Erreur inconnue
}

func ExampleMessage() {
	message, _ := httpstatuses.Message("fr", "I'm a teapot")
	fmt.Println(message)
	// Output: Je suis une théière
}
