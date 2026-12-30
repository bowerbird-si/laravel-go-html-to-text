package htmltotext

import "testing"

func FuzzConvert(f *testing.F) {
	f.Add("<blockquote><p>A<br>B</p><pre> a &amp; b</pre></blockquote>")
	f.Fuzz(func(t *testing.T, s string) { _, _ = Convert(s) })
}

func FuzzOptions(f *testing.F) {
	f.Add(byte(1), "<a href='/news'><img alt='open'></a>")
	f.Fuzz(func(t *testing.T, flags byte, s string) {
		o := Options{IgnoreErrors: flags&1 != 0, DropLinks: flags&2 != 0, CharSet: []string{"UTF-8", "windows-1252", "UTF-8,windows-1252", "auto"}[flags>>6]}
		_, _ = o.Convert(s)
	})
}
