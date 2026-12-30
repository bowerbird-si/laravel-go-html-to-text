package htmltotext_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-html-to-text"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	text, err := htmltotext.Convert("<p>Order <a href='/42'>details</a></p>")
	fmt.Println(text, err)
	// Output: Order [details](/42) <nil>
}
