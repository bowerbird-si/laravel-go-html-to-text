# laravel-go-html-to-text

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-html-to-text/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-html-to-text/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-html-to-text) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-html-to-text/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2038%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`soundasleep/html2text`](https://github.com/soundasleep/html2text): convert HTML email to plain text with links, tables and quoted replies.

Use the converter on its own or set both parts of a Laravel message from one rendered view.

## Quick start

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

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [soundasleep/html2text](https://github.com/soundasleep/html2text) 2.1.0 (commit `83502b6f8f1a`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 12 | 9 | 3 | 0 | 38 | 2026-12-30 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-html-to-text/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- The parser keeps table contents in source order. In `<table><tr><td>Tea</td></tr>After</table>` both PHP and this package return `TeaAfter`. A full HTML5 tree moves `After` before the table. Other omitted or mismatched tags can close at different points. Text after a closed HTML document stays in source order without an extra paragraph. For `<html><body>Hi</body></html><div>Bye</div>Next`, PHP puts a blank line before `Next` and this package starts the next line directly. HTML5 entity names such as `&hopf;` decode here.
- Automatic decoding prefers UTF-8 and falls back to Windows-1252. Embedded declarations cannot override it. A wrong Windows-1252 meta tag leaves `Café` intact where PHP returns `CafÃ©`. An explicit Windows-1252 byte 0x80 becomes € here and a control character in the PHP fixture. Comma lists try up to eight labels in order.
- Typed options replace PHP's option array and legacy boolean argument. Unknown keys cannot be passed directly. Malformed markup recovers without libxml warnings. The ignore flag allows decoding replacements. Errors omit message contents. Limits apply even during recovery.
- Read a file in the caller and pass its contents to the library. There is no separate file command or global PHP alias.

## Installation and configuration

Call `laravelhtmltotext.FromView(ctx, message)` from the `laravelhtmltotext` subpackage. The root package works without Laravel. See the [guide](https://github.com/bowerbird-si/laravel-go-html-to-text/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-html-to-text` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
15 tests · 38 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-html-to-text`](https://github.com/bowerbird-si/laravel-rust-html-to-text): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [soundasleep/html2text](https://github.com/soundasleep/html2text). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
