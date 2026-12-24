package footnote

import (
	"bytes"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"golang.org/x/net/html"
)

func (p *footnotePlugin) handleRender(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	state := converter.GetState[footnotes](ctx, stateKeyFootnotes)

	if state.backlinks[n] {
		return converter.RenderSuccess
	}
	if state.lists[n] {
		for _, item := range dom.AllChildElements(n) {
			renderDefinition(ctx, w, item, state.labels[item])
		}
		return converter.RenderSuccess
	}
	if label, ok := state.labels[n]; ok {
		w.WriteString("[^" + label + "]")
		return converter.RenderSuccess
	}

	return converter.RenderTryNext
}

func renderDefinition(ctx converter.Context, w converter.Writer, item *html.Node, label string) {
	var buf bytes.Buffer
	ctx.RenderChildNodes(ctx, &buf, item)

	content := bytes.TrimSpace(buf.Bytes())
	content = textutils.TrimConsecutiveNewlines(content)
	content = textutils.TrimUnnecessaryHardLineBreaks(content)

	// Needs to happen before the label is added. Otherwise a character
	// (e.g. "-" or "#") would not be recognized as being at the start of the line.
	content = ctx.UnEscapeContent(content)

	// The other lines only belong to the footnote if they are indented by four spaces.
	content = textutils.IndentFollowingLines(content, []byte("    "))

	w.WriteString("\n\n[^" + label + "]: ")
	w.Write(content)
	w.WriteString("\n\n")
}
