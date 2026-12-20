package table

import (
	"bytes"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/domutils"
	"golang.org/x/net/html"
)

// ctxKeyBlockAsHTML is set while rendering the cells of a table
// with the NewlineBehaviorHTML option.
const ctxKeyBlockAsHTML = "table_block_as_html"

// These block elements have no single-line markdown syntax,
// so they cannot be rendered as markdown inside of a table cell.
//
// By default the table is then not converted. With NewlineBehaviorHTML
// they are rendered as html tags instead (with markdown inside).
var blockTagsWithoutSingleLine = map[string]bool{
	"ul": true, "ol": true,
	"blockquote": true,
	"h1":         true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"hr":    true,
	"pre":   true,
	"table": true,
}

// The children of the elements above, that also need to be rendered as html tags.
var blockChildTags = map[string]bool{
	"li":      true,
	"caption": true, "thead": true, "tbody": true, "tfoot": true, "tr": true, "th": true, "td": true,
}

func (p *tablePlugin) handleRenderBlockInCell(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	if isEnabled, ok := ctx.Value(ctxKeyBlockAsHTML).(bool); !ok || !isEnabled {
		return converter.RenderTryNext
	}

	name := dom.NodeName(n)
	switch {
	case name == "hr":
		w.WriteString("<hr />")
		return converter.RenderSuccess

	case name == "pre":
		renderCodeBlockAsHTML(ctx, w, n)
		return converter.RenderSuccess

	case blockTagsWithoutSingleLine[name] || blockChildTags[name]:
		var buf bytes.Buffer
		ctx.RenderChildNodes(ctx, &buf, n)

		w.WriteString("<" + name)
		if start := dom.GetAttributeOr(n, "start", ""); name == "ol" && start != "" {
			w.WriteString(` start="` + html.EscapeString(start) + `"`)
		}
		w.WriteString(">")
		w.Write(bytes.TrimSpace(buf.Bytes()))
		w.WriteString("</" + name + ">")
		return converter.RenderSuccess
	}

	return converter.RenderTryNext
}

// The content of the code block must stay exactly the same. But the content of
// html tags is still parsed as markdown, so we need to escape it.
func renderCodeBlockAsHTML(ctx converter.Context, w converter.Writer, n *html.Node) {
	code, language := domutils.CollectCodeBlock(n)

	escaped := htmlTextEscaper.Replace(code)
	content := ctx.EscapeContent([]byte(escaped))
	content = bytes.ReplaceAll(content, []byte("\n"), []byte("<br />"))

	w.WriteString("<pre><code")
	if language != "" {
		w.WriteString(` class="language-` + html.EscapeString(language) + `"`)
	}
	w.WriteString(">")
	w.Write(content)
	w.WriteString("</code></pre>")
}

var htmlTextEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
