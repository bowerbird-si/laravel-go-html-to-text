// Package laravelhtmltotext prepares multipart Laravel mail.
package laravelhtmltotext

import (
	"context"
	"github.com/bowerbird-si/laravel-go-html-to-text"
	"go.laravel.com/mail"
	"go.laravel.com/view"
)

// WithHTML replaces both bodies, retaining the subject and recipients.
func WithHTML(m mail.Message, body string) (mail.Message, error) {
	text, err := htmltotext.Convert(body)
	if err != nil {
		return m, err
	}
	m.View, m.TextView, m.HTML, m.Text = "", "", body, text
	return m, nil
}

// FromView renders m.View once with m.Data before setting both parts.
func FromView(ctx context.Context, m mail.Message) (mail.Message, error) {
	body, err := view.Render(ctx, m.View, m.Data)
	if err != nil {
		return m, err
	}
	return WithHTML(m, string(body))
}
