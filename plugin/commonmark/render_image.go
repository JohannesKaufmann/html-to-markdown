package commonmark

import (
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/escape"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"golang.org/x/net/html"
)

var altReplacer = strings.NewReplacer(
	`[`, `\[`,
	`]`, `\]`,
)

// The alt description will be placed between two square brackets `[alt]`
// so make sure that those characters are escaped.
func escapeAlt(ctx converter.Context, alt string) string {
	content := escape.EscapeBackslashes([]byte(escape.EscapeHTML(alt)))
	alt = altReplacer.Replace(string(content))

	// The alt is parsed as markdown, so "*new*" would lose the asterisks.
	// Like in the normal text, the UnEscapers decide if the escaping is needed.
	for _, char := range []string{"*", "_", "`", "~"} {
		alt = strings.ReplaceAll(alt, char, string(ctx.EscapeContent([]byte(char))))
	}

	return alt
}

func (c *commonmark) renderImage(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	src := dom.GetAttributeOr(n, "src", "")
	src = strings.TrimSpace(src)
	if src == "" {
		return converter.RenderTryNext
	}

	src = ctx.AssembleAbsoluteURL(ctx, "img", src)

	title := dom.GetAttributeOr(n, "title", "")
	title = strings.ReplaceAll(title, "\n", " ")

	alt := dom.GetAttributeOr(n, "alt", "")
	alt = strings.ReplaceAll(alt, "\n", " ")
	alt = escapeAlt(ctx, alt)

	w.WriteRune('!')
	w.WriteRune('[')
	w.WriteString(alt)
	w.WriteRune(']')
	w.WriteRune('(')
	w.WriteString(src)
	if title != "" {
		// The destination and title must be seperated by a space
		w.WriteRune(' ')
		w.Write(textutils.SurroundByQuotes([]byte(title)))
	}
	w.WriteRune(')')

	return converter.RenderSuccess
}
