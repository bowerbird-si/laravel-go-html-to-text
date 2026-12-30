package laravelhtmltotext

import (
	"go.laravel.com/mail"
	"testing"
)

func TestMail(t *testing.T) {
	m, err := WithHTML(mail.Message{Subject: "Receipt", View: "old", TextView: "old"}, "<p>Paid</p>")
	if err != nil || m.Text != "Paid" || m.HTML != "<p>Paid</p>" || m.View != "" || m.TextView != "" || m.Subject != "Receipt" {
		t.Fatal(m, err)
	}
}
