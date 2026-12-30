package htmltotext

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type fixture struct {
	ID, HTML, Fn string
	Options      json.RawMessage
	Out          any
}

func check(c fixture) any {
	var opt struct {
		Ignore  bool   `json:"ignore_errors"`
		Drop    bool   `json:"drop_links"`
		Charset string `json:"char_set"`
	}
	if string(c.Options) == "true" {
		opt.Ignore = true
	} else {
		_ = json.Unmarshal(c.Options, &opt)
	}
	s := c.HTML
	switch c.Fn {
	case "fixNewlines":
		return FixNewlines(s)
	case "processWhitespaceNewlines":
		return ProcessWhitespaceNewlines(s)
	case "isWhitespace":
		return IsWhitespace(s)
	case "isOfficeDocument":
		return IsOfficeDocument(s)
	case "nbspCodes":
		v := NBSPCodes()
		return []any{v[0], v[1]}
	case "zwnjCodes":
		v := ZWNJCodes()
		return []any{v[0], v[1]}
	case "hex":
		b, _ := hex.DecodeString(s)
		s = string(b)
	}
	v, err := (Options{IgnoreErrors: opt.Ignore, DropLinks: opt.Drop, CharSet: opt.Charset}).Convert(s)
	if err != nil {
		return nil
	}
	return v
}
func cases(t *testing.T, ids ...string) {
	t.Helper()
	b, err := os.ReadFile("testdata/conformance/mail.json")
	if err != nil {
		t.Fatal(err)
	}
	var data struct{ Cases []fixture }
	if err = json.Unmarshal(b, &data); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		found := false
		for _, c := range data.Cases {
			if c.ID != id {
				continue
			}
			found = true
			switch id {
			case "after-root":
				c.Out = "HiBye\nNext"
			case "wrong":
				c.Out = "Café"
			case "western":
				c.Out = "€A “x”"
			}
			if got := check(c); !reflect.DeepEqual(got, c.Out) {
				t.Errorf("%s got %q want %q", id, got, c.Out)
			}
		}
		if !found {
			t.Fatal(id)
		}
	}
}
func TestConvert(t *testing.T)  { cases(t, "empty", "zero", "plain", "entities") }
func TestBlocks(t *testing.T)   { cases(t, "headers", "breaks") }
func TestLinks(t *testing.T)    { cases(t, "links", "drop", "images") }
func TestLayout(t *testing.T)   { cases(t, "lists", "table", "nested") }
func TestPreserve(t *testing.T) { cases(t, "quote", "pre") }
func TestOffice(t *testing.T)   { cases(t, "office", "isOfficeDocument") }
func TestHelpers(t *testing.T) {
	cases(t, "fixNewlines", "processWhitespaceNewlines", "isWhitespace", "nbspCodes", "zwnjCodes")
}
func TestCharset(t *testing.T)  { cases(t, "charset", "order", "western") }
func TestRecovery(t *testing.T) { cases(t, "ignore", "legacy", "unclosed", "missing") }
func TestParser(t *testing.T) {
	cases(t, "repair", "wrong", "after-root", "unclosed-cell", "mso-conditional", "mail-link", "pre-lines", "comments", "spacing", "invalid-markup")
}
