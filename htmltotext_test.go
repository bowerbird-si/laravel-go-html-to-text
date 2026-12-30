package htmltotext

import (
	"strings"
	"testing"
)

func TestLimits(t *testing.T) {
	for s, want := range map[string]error{strings.Repeat("x", 2097153): ErrInput, strings.Repeat("<b>", 257): ErrDepth, strings.Repeat("<hr>", 70000): ErrOutput} {
		if _, e := Convert(s); e != want {
			t.Fatal(e)
		}
	}
	if _, e := (Options{CharSet: "invalid"}).Convert("x"); e != ErrCharset {
		t.Fatal(e)
	}
	for _, n := range []int{1024, 2048, 4096} {
		if s, e := Convert(strings.Repeat("<i>x</i>", n)); e != nil || s != strings.Repeat("x", n) {
			t.Fatal(n, e)
		}
	}
}

// A reply thread nests three elements for each earlier message.
func TestLongReplyThread(t *testing.T) {
	const n = 80
	s := strings.Repeat("<div>Reply<div><blockquote>", n) + "First" + strings.Repeat("</blockquote></div></div>", n)
	text, err := Convert(s)
	if err != nil || strings.Count(text, "Reply") != n || !strings.HasSuffix(text, strings.Repeat(">", n)+" First") {
		t.Fatal(text, err)
	}
}
