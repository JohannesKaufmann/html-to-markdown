# html-to-markdown

A robust html-to-markdown converter that transforms HTML (even entire websites) into clean, readable Markdown. It supports complex formatting, customizable options, and plugins for full control over the conversion process.

Use the fully extendable [Golang library](#golang-library) or a quick [CLI command](#cli---using-it-on-the-command-line). Alternatively, try the [Online Demo](https://html-to-markdown.com) or [REST API](https://html-to-markdown.com/api) to see it in action!

Here are some _cool features_:

- **Bold & Italic:** Supports bold and italic—even within single words.

  ![](./.github/images/point_bold_italic.png)

- **List:** Handles ordered and unordered lists with full nesting support.

  ![](./.github/images/point_list.png)

- **Blockquote:** Blockquotes can include other elements, with seamless support for nested quotes.

  ![](./.github/images/point_blockquote.png)

- **Inline Code & Code Block:** Correctly handles backticks and multi-line code blocks, preserving code structure.

  ![](./.github/images/point_code.png)

- **Link & Image:** Properly formats multi-line links, adding escapes for blank lines where needed.

  ![](./.github/images/point_link_image.png)

- **Smart Escaping:** Escapes special characters only when necessary, to avoid accidental Markdown rendering.
  🗒️ [ESCAPING.md](/ESCAPING.md)

  ![](./.github/images/point_escaping.png)

- **Remove/Keep HTML:** Choose to strip or retain specific HTML tags for ultimate control over output.

  ![](./.github/images/point_wrapper.png)

- **Plugins:** Easily extend with plugins. Or create custom ones to enhance functionality.

  ![](./.github/images/point_strikethrough.png)

- **Table Plugin:** Converts tables with support for alignment, rowspan and colspan.

  ![](./.github/images/point_table.png)

---

## Usage

[💻 Golang library](#golang-library) | [📦 CLI](#cli---using-it-on-the-command-line) | [▶️ Hosted Demo](https://html-to-markdown.com) | [🌐 Hosted REST API](https://html-to-markdown.com/api)

---

## Golang Library

### Installation

```bash
go get -u github.com/JohannesKaufmann/html-to-markdown/v2
```

_Or if you want a specific commit add the suffix `/v2@commithash`_

> [!NOTE]  
> This is the documentation for the v2 library. For the old version switch to the ["v1" branch](https://github.com/JohannesKaufmann/html-to-markdown/tree/v1).

### Usage

[![Go V2 Reference](https://pkg.go.dev/badge/github.com/JohannesKaufmann/html-to-markdown/v2.svg)](https://pkg.go.dev/github.com/JohannesKaufmann/html-to-markdown/v2)

```go
package main

import (
	"fmt"
	"log"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
)

func main() {
	input := `<strong>Bold Text</strong>`

	markdown, err := htmltomarkdown.ConvertString(input)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(markdown)
	// Output: **Bold Text**
}
```

- 🧑‍💻 [Example code, basics](/examples/basics/main.go)

Use `WithDomain` to convert _relative_ links to _absolute_ links:

```go
package main

import (
	"fmt"
	"log"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
)

func main() {
	input := `<img src="/assets/image.png" />`

	markdown, err := htmltomarkdown.ConvertString(
		input,
		converter.WithDomain("https://example.com"),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(markdown)
	// Output: ![](https://example.com/assets/image.png)
}
```

The function `htmltomarkdown.ConvertString()` is a _small wrapper_ around `converter.NewConverter()` and the _base_ and _commonmark_ plugins. If you want more control, use the following:

```go
package main

import (
	"fmt"
	"log"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
)

func main() {
	input := `<strong>Bold Text</strong>`

	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(
				commonmark.WithStrongDelimiter("__"),
				// ...additional configurations for the plugin
			),

			// ...additional plugins (e.g. table)
		),
	)

	markdown, err := conv.ConvertString(input)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(markdown)
	// Output: __Bold Text__
}
```

- 🧑‍💻 [Example code, options](/examples/options/main.go)

> [!NOTE]  
> If you use `NewConverter` directly make sure to also **register the commonmark and base plugin**.

---

### Keep, Remove or Change Tags

![](./.github/images/tag_type_renderer.png)

You can specify how different HTML tags should be handled during conversion.

Here are the examples for the screenshot above:

```go
// Remove <nav> completely
conv.Register.TagType(
	"nav",
	converter.TagTypeRemove,
	converter.PriorityStandard,
)

// Keep <b> and everything inside it as HTML
conv.Register.RendererFor(
	"b",
	converter.TagTypeInline,
	base.RenderAsHTML,
	converter.PriorityEarly,
)

// Keep <article> as HTML, but convert its content to markdown
conv.Register.RendererFor(
	"article",
	converter.TagTypeBlock,
	base.RenderAsHTMLWrapper,
	converter.PriorityStandard,
)
```

There are several [pre-built renderers](/plugin/base/renderers.go) available. For example:

- `RenderAsHTML` will render the node (including children) as HTML.
- `RenderAsHTMLWrapper` will render the node as HTML and render the children as markdown.
- You can also write your own (see [Custom Rules](#custom-rules)).

**Custom elements** are treated as _inline_ by default, just like in the browser. If yours is a block, register it:

```go
// Input:  <my-card>First</my-card> <my-card>Second</my-card>
//
// Before: "First Second"
// After: "First\n\nSecond"
conv.Register.TagType(
	"my-card",
	converter.TagTypeBlock,
	converter.PriorityStandard,
)
```

Some tags are _removed by default_ (e.g. `head`, `script`, `style`). To keep the content, register the tag type with `PriorityEarly`, so that it runs **before** the default:

```go
// Input:  <head><title>My Page</title></head><body><p>Content</p></body>
//
// Before: "Content"
// After:  "My Page\n\nContent"
conv.Register.TagType(
	"head",
	converter.TagTypeBlock,
	converter.PriorityEarly, // <-- before the default (PriorityStandard)
)
```

All other tags without a markdown equivalent (e.g. `<u>`, `<sup>`, `<mark>`) lose the tag, but keep their text. They are rendered as if they were just a `<span>` (or a `<div>` for block elements).

On the [command line](#cli---using-it-on-the-command-line), use `--exclude-selector="nav"` to remove elements.

### Custom Rules

For your own logic, write a function and **register** it:

```go
// Input: <p>This is <mark>very <strong>important</strong></mark></p>
//
// Output: This is ==very **important**==
conv.Register.RendererFor(
	"mark",
	converter.TagTypeInline,
	renderHighlight, // <-- our own function
	converter.PriorityStandard,
)

func renderHighlight(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	w.WriteString("==")
	ctx.RenderChildNodes(ctx, w, n)
	w.WriteString("==")

	return converter.RenderSuccess
}
```

`RenderChildNodes` converts everything inside the tag, using all the other registered renderers. That's why the `<strong>` also becomes `**important**`, without any extra code.

To handle only _some_ of the elements, return `RenderTryNext` for the others. Then the next renderer gets its turn:

```go
// Input:  <p><span class="highlight">important</span> and <span>normal</span></p>
//
// Output: ==important== and normal
conv.Register.RendererFor(
	"span",
	converter.TagTypeInline,
	renderSpan,
	converter.PriorityStandard,
)

func renderSpan(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	if dom.GetAttributeOr(n, "class", "") != "highlight" {
		// Not a highlight, so let the next renderer handle it
		return converter.RenderTryNext
	}

	w.WriteString("==")
	ctx.RenderChildNodes(ctx, w, n)
	w.WriteString("==")

	return converter.RenderSuccess
}
```

#### Going further

A _renderer_ is only one of the steps you can hook into:

```
     [HTML]
       │
       ▼
  PreRenderer        change the HTML nodes before rendering
       │
       ▼
   Renderer          write the markdown for a node
       │               └─ TextTransformer: change the text
       ▼
  PostRenderer       change the finished markdown
       │
       ▼
   [Markdown]
```

- `RendererFor` from above is a small helper around `TagType` and `Renderer`.

- `TextTransformer` is called for `#text` nodes, so the actual text inside of `<p>`, `<span>`, ... It receives the text and returns the changed one.

- 🧑‍💻 [Example code, register](/examples/register/main.go)

Everything is registered on `conv.Register`, so let the autocomplete guide you:

![](./.github/images/autocomplete_register.png)

Do you use the same rules in multiple projects, or could others benefit from them? Package them as a [plugin](#writing-plugins).

### Plugins

#### Published Plugins

These are the plugins located in the [plugin folder](/plugin):

| Name                  | Description                                                                                        |
| --------------------- | -------------------------------------------------------------------------------------------------- |
| Base                  | Implements basic shared functionality (e.g. removing nodes)                                        |
| Commonmark            | Implements Markdown according to the [Commonmark Spec](https://spec.commonmark.org/)               |
|                       |                                                                                                    |
| GitHubFlavored        | _planned_                                                                                          |
| TaskListItems         | _planned_                                                                                          |
| Footnote              | Converts footnotes (e.g. from Hugo, GitHub, Pandoc) to the `[^1]` syntax.                          |
| Strikethrough         | Converts `<strike>`, `<s>`, and `<del>` to the `~~` syntax.                                        |
| Table                 | Implements Tables according to the [GitHub Flavored Markdown Spec](https://github.github.com/gfm/) |
| Math                  | Keeps math expressions (e.g. `$\lambda$`) intact and converts `<math>` to markdown math.           |
| Lazyload              | Uses the actual url for lazy loaded images (e.g. `data-src`).                                      |
|                       |                                                                                                    |
| VimeoEmbed            | _planned_                                                                                          |
| YoutubeEmbed          | _planned_                                                                                          |
|                       |                                                                                                    |
| ConfluenceCodeBlock   | _planned_                                                                                          |
| ConfluenceAttachments | _planned_                                                                                          |

> [!NOTE]  
> Not all the plugins from v1 are already ported to v2. These will soon be implemented...

#### Table Plugin

Markdown tables can only have _one line_ per cell. With `table.WithNewlineBehavior` you choose what happens to a table that has more than that in a cell:

- `"skip"` (default): The table is given up and its content is rendered as normal Markdown.
- `"preserve"`: Line breaks and paragraphs become `<br />`. Tables with lists, blockquotes, code blocks, headings or nested tables are still skipped.
- `"html"` (✨ preferred ✨): Like `"preserve"`, but those blocks are written as HTML tags with Markdown inside. That way the table is kept.

If your Markdown renderer allows HTML (most do), use `"html"`:

```go
conv := converter.NewConverter(
    converter.WithPlugins(
        base.NewBasePlugin(),
        commonmark.NewCommonmarkPlugin(),
        table.NewTablePlugin(
            table.WithNewlineBehavior(table.NewlineBehaviorHTML),
        ),
    ),
)
```

On the command line that is:

```bash
html2markdown --plugin-table --opt-table-newline-behavior=html
```

For example:

```html
<table>
  <tr>
    <th>Plan</th>
    <th>Features</th>
  </tr>
  <tr>
    <td>Free</td>
    <td>Up to <strong>3</strong> projects.<br />Community support.</td>
  </tr>
  <tr>
    <td>Pro</td>
    <td>
      <ul>
        <li><strong>Unlimited</strong> projects</li>
        <li>Email support</li>
      </ul>
    </td>
  </tr>
</table>
```

```markdown
| Plan | Features                                                       |
| ---- | -------------------------------------------------------------- |
| Free | Up to **3** projects.<br />Community support.                  |
| Pro  | <ul><li>**Unlimited** projects</li><li>Email support</li></ul> |
```

There are more options (`WithSpanCellBehavior`, `WithCellPaddingBehavior`, `WithSkipEmptyRows`, `WithHeaderPromotion`, `WithPresentationTables`): see the [GoDoc](https://pkg.go.dev/github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table), or use the `--opt-table-...` flags on the command line.

#### Lazyload Plugin

Many websites load their images with JavaScript. The `src` is then empty or just a placeholder, and the actual url is in an attribute like `data-src`:

```html
<img src="/blank.gif" data-src="/cat.jpg" alt="Cat" />
```

With this plugin you get `![Cat](/cat.jpg)` instead of `![Cat](/blank.gif)`. It also works if the actual image is only in a `<noscript>` after the placeholder. If a website uses its own attribute, you can add it:

```go
conv := converter.NewConverter(
    converter.WithPlugins(
        base.NewBasePlugin(),
        commonmark.NewCommonmarkPlugin(),
        lazyload.NewLazyloadPlugin(
            lazyload.WithImageSrcAttributes("data-image-url"),
        ),
    ),
)
```

#### Math Plugin

Some characters that are used a lot in math (`_`, `*`, `\`, ...) have a special meaning in markdown. Since the content of a math expression must not be escaped, the "math" plugin keeps it exactly as it is:

```html
<p>some formula: $\lambda_{max}$</p>
```

```markdown
some formula: $\lambda_{max}$
```

The same plugin converts MathML back to markdown math. MathJax and KaTeX both render `<math>` elements and usually keep the original TeX source (in an `annotation` element or the `alttext` attribute):

```html
<math><semantics><mrow><mi>λ</mi></mrow><annotation encoding="application/x-tex">\lambda</annotation></semantics></math>
```

```markdown
$\lambda$
```

```go
conv := converter.NewConverter(
    converter.WithPlugins(
        base.NewBasePlugin(),
        commonmark.NewCommonmarkPlugin(),
        math.NewMathPlugin(),
    ),
)
```

The plugin is _opt-in_ and never enabled by default, because detecting math is a heuristic (e.g. `costs $5 and $10` must not become math) and the escaping changes the output.

If the page uses other delimiters (e.g. `\(x\)` instead of `$x$`) they can be configured:

```go
math.NewMathPlugin(
    math.WithInlineDelimiters(`\(`, `\)`),
    math.WithDisplayDelimiters(`\[`, `\]`),
)
```

On the command line that is:

```bash
html2markdown --plugin-math
```

---

These are the plugins in other repositories:

| Name                         | Description         |
| ---------------------------- | ------------------- |
| \[Plugin Name\]\(Your Link\) | A short description |

#### Writing Plugins

You believe that your [custom rules](#custom-rules) could also benefit others? Package them into a **plugin** and publish it.

A plugin is a name plus the same `Register` calls:

```go
type highlightPlugin struct{}

func NewHighlightPlugin() converter.Plugin {
	return &highlightPlugin{}
}

func (p *highlightPlugin) Name() string {
	return "highlight"
}

func (p *highlightPlugin) Init(conv *converter.Converter) error {
	conv.Register.RendererFor(
		"mark",
		converter.TagTypeInline,
		renderHighlight, // <-- the function from "Custom Rules"
		converter.PriorityStandard,
	)
	return nil
}
```

Then use it like `converter.WithPlugins(..., NewHighlightPlugin())`, next to the base and commonmark plugins.

Have a look at the [plugin folder](/plugin) to see how the existing plugins do it. Then add yours to the table above.

---

---

## CLI - Using it on the command line

Using the Golang library provides the most customization, while the CLI is the simplest way to get started.

### Installation

#### Homebrew Tap

```bash
brew install JohannesKaufmann/tap/html2markdown
```

#### Debian

A `deb` package is available. See the [Setup Instructions](https://cloudsmith.io/~html-to-markdown/repos/stable/setup/#formats-deb).

_Note: Support for other Linux distributions is tracked in [#119](https://github.com/JohannesKaufmann/html-to-markdown/issues/119)_

#### Pre-compiled Binaries

Download pre-compiled binaries for Linux, macOS or Windows from the [releases page](https://github.com/JohannesKaufmann/html-to-markdown/releases). Extract the archive and copy the executable to a location in your system PATH (e.g. `/usr/local/bin`).

#### Installation via Go

If you have Go installed, you can install the CLI directly using:

```bash
go install github.com/JohannesKaufmann/html-to-markdown/v2/cli/html2markdown@latest
```

This will download the source code and compile it into an executable in your Go binary directory (typically `$GOPATH/bin`).

#### Build from Source

Binaries are automatically built via [GoReleaser](https://goreleaser.com/) and attached to each [release](https://github.com/JohannesKaufmann/html-to-markdown/releases).

To build locally (requires Go):

```bash
go build ./cli/html2markdown
```

### Version

```bash
html2markdown --version
```

> [!NOTE]  
> Make sure that `--version` prints `2.X.X` as there is a different CLI for V2 of the converter.

### Usage

```bash
$ echo "<strong>important</strong>" | html2markdown

**important**
```

```text
$ curl --no-progress-meter http://example.com | html2markdown

# Example Domain

This domain is for use in illustrative examples in documents. You may use this domain in literature without prior coordination or asking for permission.

[More information...](https://www.iana.org/domains/example)
```

```bash
$ html2markdown --input file.html --output file.md

$ html2markdown --input "src/*.html" --output "dist/"
```

Use `--help` to learn about the configurations, for example:

- `--domain="https://example.com"` to convert _relative_ links to _absolute_ links.
- `--exclude-selector=".ad"` to exclude the html elements with `class="ad"` from the conversion.
- `--include-selector="article"` to only include the `<article>` html elements in the conversion.
- `--opt-link-style="referenced_index"` to place the urls of links at the bottom.
- `--plugin-strikethrough`, `--plugin-table`, `--plugin-lazyload`, `--plugin-math` or `--plugin-footnote` to enable plugins.

_(The cli does not support every option yet. Over time more customization will be added)_

---

---

## FAQ

### Why does the output look different than the website?

The goal is to **mirror** what a browser would display. But only the HTML itself is considered:

- **No CSS:** Styles are not applied, so elements that are hidden with CSS still show up in the output.
- **No JavaScript:** Content that is added by scripts is missing.
  - For lazy loaded images there is the [Lazyload Plugin](#lazyload-plugin).
- **No external files:** Stylesheets, scripts, iframes, ... are not loaded.

Want to remove something from the output? See [Keep, Remove or Change Tags](#keep-remove-or-change-tags).

### Character Encoding

Regardless of which method you use (`ConvertString()`, `ConvertNode()`, etc.), the input is expected to _already_ be UTF-8 encoded. Under the hood, Go's `html.Parse()` is used to build the DOM and it requires UTF-8. It does not detect or convert other charsets.

If your HTML uses a different charset (e.g. `ISO-8859-1`, `Windows-1252`), the replacement character `�` may appear in the output instead of the correct letters.

This library does not handle charset detection or conversion. It is your responsibility to decode the HTML to UTF-8 before passing it in. When fetching HTML over HTTP, the `Content-Type` header tells you the charset. When reading from a file, you may need to detect it from `<meta>` tags or by inspecting the bytes. The [`golang.org/x/net/html/charset`](https://pkg.go.dev/golang.org/x/net/html/charset) package can help with these cases.

### Custom Rules & Plugins

The output is not what you want? You can change almost everything:

- **Keep or remove a tag:** See [Keep, Remove or Change Tags](#keep-remove-or-change-tags).
- **Write your own logic:** See [Custom Rules](#custom-rules).
- **Share your logic with others:** See [Writing Plugins](#writing-plugins).

### Bugs

You found a bug?

[Open an issue](https://github.com/JohannesKaufmann/html-to-markdown/issues/new/choose) with the HTML snippet that does not produce the expected results. Please, please, please _submit the HTML snippet_ that caused the problem. Otherwise it is very difficult to reproduce and fix...

### Security

This library produces markdown that is readable and can be changed by humans.

Once you convert this markdown back to HTML (e.g. using [goldmark](https://github.com/yuin/goldmark) or [blackfriday](https://github.com/russross/blackfriday)) you need to be careful of malicious content.

This library does NOT sanitize untrusted content. Use an HTML sanitizer such as [bluemonday](https://github.com/microcosm-cc/bluemonday) before displaying the HTML in the browser.

🗒️ [SECURITY.md](/SECURITY.md) if you find a security vulnerability

### Goroutines

You can use the `Converter` from (multiple) goroutines. Internally a mutex is used & there is a test to verify that behaviour.

### Escaping & Backslash

Some characters have a special meaning in markdown (e.g. "\*" for emphasis). The backslash `\` character is used to "escape" those characters. That is perfectly safe and won't be displayed in the final render.

🗒️ [ESCAPING.md](/ESCAPING.md)

This also means that markdown inside the HTML _stays plain text_, just like in the browser:

```
<p># abc</p>    →    \# abc
```

### Contributing

You want to contribute? That's great to hear! There are many ways to help:

Helping to answer questions, triaging issues, writing documentation, writing code, ...

If you want to make a code change: Please first discuss the change you wish to make, by opening an issue. I'm also happy to guide you to where a change is most likely needed. There are also extensive tests (see below) so you can freely experiment 🧑‍🔬

_Note: The outside API should not change because of backwards compatibility..._

### Testing

You don't have to be afraid of breaking the converter, since there are many "Golden File" tests:

Add your problematic HTML snippet to one of the `.in.html` files in the `testdata` folders. Then run `go test -update` and have a look at which `.out.md` files changed in GIT.

You can now change the internal logic and inspect what impact your change has by running `go test -update` again.

_Note: Before submitting your change as a PR, make sure that you run those tests and check the files into GIT..._

### License

Unless otherwise specified, the project is licensed under the terms of the MIT license.

🗒️ [LICENSE](/LICENSE)
