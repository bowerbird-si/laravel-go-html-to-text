package laravelhtmltotext_test

import (
	"context"
	"github.com/bowerbird-si/laravel-go-html-to-text/laravelhtmltotext"
	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"testing"
	"testing/fstest"
)

func receipt(ctx context.Context) (mail.Message, error) {
	return laravelhtmltotext.FromView(ctx, mail.Message{
		Subject: "Receipt", View: "mail.receipt", Data: map[string]any{"total": 42},
	})
}

func TestReceipt(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Views: fstest.MapFS{"mail/receipt.html": {Data: []byte("<p>Total {{.total}}</p>")}}})
	m, err := receipt(client.Context())
	if err != nil || m.HTML != "<p>Total 42</p>" || m.Text != "Total 42" || m.View != "" {
		t.Fatal(m, err)
	}
}
