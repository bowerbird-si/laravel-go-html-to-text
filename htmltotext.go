package htmltotext

import (
	"bytes"
	"errors"
	"golang.org/x/net/html"
	"golang.org/x/text/encoding/htmlindex"
	"strings"
	"unicode/utf8"
)

const maxBytes = 1 << 20
const trim = " \t\r\n\x00\v"

var (
	// ErrInput reports an oversized message.
	ErrInput = errors.New("reduce HTML to 2 MiB or less")
	// ErrDepth reports too many open elements.
	ErrDepth = errors.New("reduce nesting to 256 elements or fewer")
	// ErrOutput reports excess output or intermediate work.
	ErrOutput = errors.New("reduce text or nested quotes")
	// ErrCharset reports unsupported or invalid encoding.
	ErrCharset = errors.New("select a matching character set")
)

// Options mirrors Html2Text::defaultOptions. The zero value uses automatic detection.
type Options struct {
	// IgnoreErrors permits replacement characters in undecodable input.
	IgnoreErrors bool
	// DropLinks omits destinations for links with labels.
	DropLinks bool
	// CharSet accepts an encoding label or a comma-separated preference list.
	CharSet string
}

// Convert uses the defaults of Html2Text::convert.
func Convert(s string) (string, error) { return Options{}.Convert(s) }
func (o Options) decode(s string) (string, error) {
	if len(s) > 2*maxBytes {
		return "", ErrInput
	}
	if len(o.CharSet) > 256 {
		return "", ErrCharset
	}
	for i, label := range strings.Split(o.CharSet, ",") {
		if i >= 8 {
			break
		}
		label = strings.TrimSpace(label)
		if label == "" || label == "auto" || label == "0" {
			if utf8.ValidString(s) {
				return s, nil
			}
			label = "windows-1252"
		}
		enc, err := htmlindex.Get(label)
		if err != nil {
			return "", ErrCharset
		}
		decoded, err := enc.NewDecoder().String(s)
		if err == nil && (o.IgnoreErrors || !strings.ContainsRune(decoded, utf8.RuneError) || utf8.ValidString(s) && strings.ContainsRune(s, utf8.RuneError)) {
			return decoded, nil
		}
	}
	return "", ErrCharset
}

// Convert renders HTML using the requested options.
func (o Options) Convert(s string) (string, error) {
	s, err := o.decode(s)
	if err != nil {
		return "", err
	}
	d := document{stack: []*frame{{}}, office: IsOfficeDocument(s), drop: o.DropLinks}
	if d.office {
		s = strings.ReplaceAll(strings.ReplaceAll(s, "<o:p>", ""), "</o:p>", "")
	}
	s = strings.Trim(FixNewlines(s), trim)
	if s == "0" {
		return "", nil
	}
	z := html.NewTokenizer(strings.NewReader(s))
	for {
		kind := z.Next()
		switch kind {
		case html.ErrorToken:
			for len(d.stack) > 1 && d.err == nil {
				d.finish()
			}
			if d.err != nil {
				return "", d.err
			}
			return ProcessWhitespaceNewlines(d.top().out.String()), nil
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			d.imply(t.Data)
			if d.err != nil {
				return "", d.err
			}
			if len(d.stack) > 256 {
				return "", ErrDepth
			}
			f := &frame{name: t.Data, pre: d.top().pre || t.Data == "pre"}
			for i := len(t.Attr) - 1; i >= 0; i-- {
				a := t.Attr[i]
				switch a.Key {
				case "href":
					f.href = a.Val
				case "title":
					f.title = a.Val
				case "alt":
					f.alt = a.Val
				case "name":
					f.named = a.Val != ""
				case "class":
					f.mso = a.Val == "MsoNormal"
				}
			}
			d.stack = append(d.stack, f)
			switch t.Data {
			case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr":
				d.finish()
			default:
				if kind == html.SelfClosingTagToken {
					d.finish()
				}
			}
		case html.EndTagToken:
			tag := z.Token().Data
			d.close(tag)
			if tag == "html" && len(d.stack) == 1 {
				d.top().prev = ""
			}
		case html.TextToken:
			d.text(string(z.Text()))
		case html.CommentToken:
			if !bytes.HasPrefix(z.Raw(), []byte("<?")) {
				d.add("#comment", "")
			}
		}
		if d.err != nil {
			return "", d.err
		}
	}
}

// IsOfficeDocument checks the Office marker as in Html2Text::isOfficeDocument.
func IsOfficeDocument(s string) bool { return strings.Contains(s, "urn:schemas-microsoft-com:office") }

// FixNewlines normalizes CRLF and CR as in Html2Text::fixNewlines.
func FixNewlines(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// NBSPCodes is the pair of spellings from Html2Text::nbspCodes.
func NBSPCodes() [2]string { return [2]string{"\u00a0", "\\u00a0"} }

// ZWNJCodes is the pair of spellings from Html2Text::zwnjCodes.
func ZWNJCodes() [2]string { return [2]string{"\u200c", "\\u200c"} }
func render(s string) string {
	for _, c := range NBSPCodes() {
		s = strings.ReplaceAll(s, c, " ")
	}
	for _, c := range ZWNJCodes() {
		s = strings.ReplaceAll(s, c, "")
	}
	return s
}

// IsWhitespace applies Html2Text::isWhitespace substitutions before testing.
func IsWhitespace(s string) bool { return strings.Trim(render(s), " \t\r\n") == "" }
func trailing(s string) string {
	var b strings.Builder
	for line := range strings.SplitAfterSeq(s, "\n") {
		if t, ok := strings.CutSuffix(line, "\n"); ok {
			b.WriteString(strings.TrimRight(t, " \t"))
			b.WriteByte('\n')
		} else {
			b.WriteString(line)
		}
	}
	return b.String()
}

// ProcessWhitespaceNewlines applies Html2Text::processWhitespaceNewlines to rendered text.
func ProcessWhitespaceNewlines(s string) string {
	a := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\t' {
			a = bytes.TrimRight(a, " ")
		}
		if c == ' ' && len(a) > 0 && a[len(a)-1] == '\t' {
			continue
		}
		a = append(a, c)
	}
	var b strings.Builder
	for line := range strings.SplitAfterSeq(strings.TrimLeft(string(a), trim), "\n") {
		b.WriteString(strings.TrimLeft(line, " \t"))
	}
	s = FixNewlines(trailing(strings.TrimRight(render(b.String()), trim)))
	a = a[:0]
	for i := 0; i < len(s); i++ {
		if s[i] != '\n' || !bytes.HasSuffix(a, []byte("\n\n")) {
			a = append(a, s[i])
		}
	}
	return string(a)
}
func truth(s string) bool { return s != "" && s != "0" }

type frame struct {
	name, title, href, alt, prev string
	named, mso, pre              bool
	out                          bytes.Buffer
	end                          int
}
type document struct {
	stack        []*frame
	office, drop bool
	work         int
	err          error
}

func (d *document) top() *frame { return d.stack[len(d.stack)-1] }
func (d *document) add(tag, s string) {
	f := d.top()
	start := f.out.Len()
	if start+len(s) > 4*maxBytes {
		d.err = ErrOutput
		return
	}
	f.out.WriteString(s)
	if tag != "#text" || !IsWhitespace(s) {
		f.end = f.out.Len()
		if tag == "br" && f.prev == "#text" {
			f.end = start
		}
		f.prev = tag
	}
}
func (d *document) text(s string) {
	s = render(s)
	f := d.top()
	if f.pre {
		s = strings.ReplaceAll(trailing("\n"+strings.Trim(s, " \t\n\r")+"\n"), "\n", "\r")
	} else {
		var b strings.Builder
		space := false
		for _, c := range s {
			switch c {
			case ' ', '\t', '\n', '\r', '\f':
				if !space {
					b.WriteByte(' ')
				}
				space = true
			default:
				b.WriteRune(c)
				space = false
			}
		}
		s = b.String()
		if (f.prev == "p" || f.prev == "div") && !IsWhitespace(s) {
			s = "\n" + s
		}
	}
	d.add("#text", s)
}
func (f *frame) link(drop bool) string {
	label := strings.Trim(f.out.String(), trim)
	bracket := strings.HasPrefix(label, "[") && strings.HasSuffix(label, "]")
	if bracket {
		label = label[1 : len(label)-1]
	}
	if (bracket || !truth(label)) && truth(f.title) {
		label = f.title
	}
	if f.href == "" {
		if f.named && !drop {
			return "[" + label + "]"
		}
		return label
	}
	for _, prefix := range []string{"", "mailto:", "http://", "https://"} {
		if f.href == prefix+label {
			return label
		}
	}
	if !truth(label) {
		return f.href
	}
	if drop {
		return label
	}
	return "[" + label + "](" + f.href + ")"
}
func (d *document) close(tag string, stop ...string) {
	for i := len(d.stack) - 1; i > 0; i-- {
		n := d.stack[i].name
		for _, v := range stop {
			if n == v {
				return
			}
		}
		if n == tag {
			for len(d.stack) > i && d.err == nil {
				d.finish()
			}
			return
		}
	}
}
func (d *document) imply(n string) {
	switch n {
	case "title", "meta", "style", "link", "script", "head":
	default:
		d.close("head")
	}
	switch n {
	case "p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "ul", "ol", "pre", "table", "blockquote":
		d.close("p", "table")
	case "li":
		d.close("li", "ul", "ol")
	case "td", "th":
		d.close("td", "table", "tr")
		d.close("th", "table", "tr")
	case "tr":
		d.close("tr", "table")
	case "a":
		d.close("a")
	}
}
func (d *document) finish() {
	f := d.top()
	d.stack = d.stack[:len(d.stack)-1]
	f.out.Truncate(f.end)
	d.work += f.end
	if d.work > 32*maxBytes {
		d.err = ErrOutput
		return
	}
	s := f.out.String()
	prev := d.top().prev != ""
	switch f.name {
	case "style", "head", "title", "meta", "script":
		s = ""
	case "hr":
		s = strings.Repeat("-", 63) + "\n"
		if prev {
			s = "\n" + s
		}
	case "p", "h1", "h2", "h3", "h4", "h5", "h6", "pre":
		if f.name == "p" && d.office && f.mso {
			s += "\n"
		} else {
			s = "\n\n" + s + "\n\n"
		}
	case "ol", "ul":
		s = "\n\n" + s
	case "td", "th":
		s = "\t" + s
	case "div":
		if prev {
			s = "\n" + s
		}
	case "tr":
		s = "\n" + s
	case "li":
		s = "- " + s + "\n"
	case "br":
		s = "\n"
	case "img":
		s = ""
		if truth(f.title) {
			s = "[" + f.title + "]"
		} else if truth(f.alt) {
			s = "[" + f.alt + "]"
		}
	case "a":
		s = f.link(d.drop)
	case "blockquote":
		s = strings.ReplaceAll("\n\n> "+strings.ReplaceAll(ProcessWhitespaceNewlines(s), "\n", "\n> ")+"\n\n", "\n> >", "\n>>")
	}
	d.add(f.name, s)
}
