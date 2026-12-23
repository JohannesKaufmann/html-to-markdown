package commonmark

import (
	"bytes"
	"slices"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"github.com/JohannesKaufmann/html-to-markdown/v2/marker"
	"golang.org/x/net/html"
)

func (c *commonmark) renderBlockquote(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	var buf bytes.Buffer
	ctx.RenderChildNodes(ctx, &buf, n)

	content := buf.Bytes()
	content = bytes.TrimSpace(content)
	if content == nil {
		return converter.RenderSuccess
	}

	content = textutils.TrimConsecutiveNewlines(content)
	content = textutils.TrimUnnecessaryHardLineBreaks(content)

	// Needs to happen before the prefix is added. Otherwise a character
	// (e.g. "-" or "#") would not be recognized as being at the start of the line.
	content = ctx.UnEscapeContent(content)

	prefix := []byte{'>', ' '}
	content = textutils.PrefixLines(content, prefix)

	// The newlines inside of code blocks are (temporarily) replaced with a marker,
	// so PrefixLines does not see them. These lines also need the prefix.
	prefixedCodeBlockNewline := append(slices.Clone(marker.BytesMarkerCodeBlockNewline), prefix...)
	content = bytes.ReplaceAll(content, marker.BytesMarkerCodeBlockNewline, prefixedCodeBlockNewline)

	w.WriteRune('\n')
	w.WriteRune('\n')
	w.Write(content)
	w.WriteRune('\n')
	w.WriteRune('\n')

	return converter.RenderSuccess
}
