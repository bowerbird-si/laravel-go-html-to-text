package laravelhtmltotext_test

import "testing"
import "github.com/bowerbird-si/laravel-go-html-to-text"

func preview(html string) (string, error) {
	return (htmltotext.Options{DropLinks: true}).Convert(html)
}

func TestPreview(t *testing.T) {
	text, err := preview("<a href='/42'>Details</a>")
	if err != nil || text != "Details" {
		t.Fatal(text, err)
	}
}
