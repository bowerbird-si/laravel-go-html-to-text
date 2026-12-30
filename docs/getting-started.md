# Getting started

Use Go 1.27 or later and Laravel 0.7 for the mail example.

```sh
go get github.com/bowerbird-si/laravel-go-html-to-text@v0.1.0
```

```go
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
```

Save this as `example_test.go` and run `go test`.

## Recipes

### Send a receipt with one template

Create a view named `mail.receipt` that prints the total. In an application context, render the HTML once and set both bodies before sending the message through your configured mailer.

```go
package receipt

import (
    "context"
    "go.laravel.com/mail"
    "github.com/bowerbird-si/laravel-go-html-to-text/laravelhtmltotext"
)

func receipt(ctx context.Context) (mail.Message, error) {
    return laravelhtmltotext.FromView(ctx, mail.Message{
        Subject: "Receipt", View: "mail.receipt", Data: map[string]any{"total": 42},
    })
}
```

This replaces Laravel's automatic text alternative. The template runs in HTML mode. Use the framework's own text view if it needs separate content. Propagate conversion failures before sending.

### Omit destinations in a preview

```go
package receipt

import "github.com/bowerbird-si/laravel-go-html-to-text"

func preview(html string) (string, error) {
    return (htmltotext.Options{DropLinks: true}).Convert(html)
}
```

An empty link still prints its destination. Use a separate redaction step if links contain private data.

## Troubleshooting

If accented text looks wrong, pass the original bytes with the correct character set. For an encoding error, check the label and input bytes. For a size or nesting error, simplify the template or supply a separate text view.

## Next

See [options and PHP differences](migrating-from-php.md) and [input limits](security.md).
