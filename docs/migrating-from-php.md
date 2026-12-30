# Migrating from PHP

```php
$text = Soundasleep\Html2Text::convert($html, ['drop_links' => true]);
```

```go
package receipt

import "github.com/bowerbird-si/laravel-go-html-to-text"

func preview(html string) (string, error) {
    return (htmltotext.Options{DropLinks: true}).Convert(html)
}
```

| PHP | Go | Default |
| --- | --- | --- |
| convert, convert_html_to_text | Convert | Preserve labeled links |
| defaultOptions | Options{} | Automatic decoding |
| drop_links | DropLinks | false |
| ignore_errors | IgnoreErrors | false |
| char_set | CharSet | auto |
| fixNewlines, fix_newlines | FixNewlines | CRLF and CR become LF |
| processWhitespaceNewlines | ProcessWhitespaceNewlines | Trim lines and collapse blank lines |
| isOfficeDocument, isWhitespace | IsOfficeDocument, IsWhitespace | Test the namespace or visible text |
| nbspCodes, zwnjCodes | NBSPCodes, ZWNJCodes | Unicode and literal escapes |

Both list types use hyphens. Cells use tabs. Quoted lines start with `>`. Images use title before alt. Non-breaking spaces become spaces and zero-width non-joiners disappear. Preformatted lines preserve internal indentation.

## Differences from PHP

- The parser keeps table contents in source order. In `<table><tr><td>Tea</td></tr>After</table>` both PHP and this package return `TeaAfter`. A full HTML5 tree moves `After` before the table. Other omitted or mismatched tags can close at different points. Text after a closed HTML document stays in source order without an extra paragraph. For `<html><body>Hi</body></html><div>Bye</div>Next`, PHP puts a blank line before `Next` and this package starts the next line directly. HTML5 entity names such as `&hopf;` decode here.
- PHP drops an HTML5 element such as `<section>`, with its text, when a style or script element comes first. For `<style>a{}</style><section>Hi</section>` this package returns `Hi`.
- Automatic decoding prefers UTF-8 and falls back to Windows-1252. Embedded declarations cannot override it. A wrong Windows-1252 meta tag leaves `Café` intact where PHP returns `CafÃ©`. An explicit Windows-1252 byte 0x80 becomes € here and a control character in the PHP fixture. Comma lists try up to eight labels in order.
- Typed options replace PHP's option array and legacy boolean argument. Unknown keys cannot be passed directly. Malformed markup recovers without libxml warnings. The ignore flag allows decoding replacements. Errors omit message contents. Limits apply even during recovery.
- Read a file in the caller and pass its contents to the library. There is no separate file command or global PHP alias.
