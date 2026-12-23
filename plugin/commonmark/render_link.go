package commonmark

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"golang.org/x/net/html"
)

// link in commonmark contains
// - the link text (the visible text)
// - a link destination (the URI that is the link destination)
// - an optional link title
// The title & alt need to stay on one line, since a blank line would end the link.
var newlineReplacer = strings.NewReplacer(
	"\r\n", " ",
	"\r", " ",
	"\n", " ",
)

type link struct {
	*html.Node

	before  []byte
	content []byte
	after   []byte

	href  string
	title string
}

// destination returns the url with the optional title, e.g. `/page "title"`
func (l *link) destination() string {
	if l.title == "" {
		return l.href
	}

	// The destination and title must be separated by a space
	return l.href + " " + string(textutils.SurroundByQuotes([]byte(l.title)))
}

func (c *commonmark) renderLinkInlined(w converter.Writer, l *link) converter.RenderStatus {

	w.Write(l.before)
	w.WriteRune('[')
	w.Write(l.content)
	w.WriteRune(']')
	w.WriteRune('(')
	w.WriteString(l.destination())
	w.WriteRune(')')
	w.Write(l.after)

	return converter.RenderSuccess
}

const stateKeyLinkDefinitions = "commonmark_link_definitions"

func (c *commonmark) renderLinkReferencedIndex(ctx converter.Context, w converter.Writer, l *link) converter.RenderStatus {
	destination := l.destination()

	// A link can be rendered multiple times (e.g. if a table could not be converted).
	// So the same destination always needs to result in the same index.
	var index int
	converter.UpdateState(ctx, stateKeyLinkDefinitions, func(definitions map[string]int) map[string]int {
		if definitions == nil {
			definitions = make(map[string]int)
		}
		if definitions[destination] == 0 {
			definitions[destination] = len(definitions) + 1
		}

		index = definitions[destination]
		return definitions
	})

	w.Write(l.before)
	w.WriteRune('[')
	w.Write(l.content)
	w.WriteString("][" + strconv.Itoa(index) + "]")
	w.Write(l.after)

	return converter.RenderSuccess
}

func (c *commonmark) handlePostRenderLinkDefinitions(ctx converter.Context, content []byte) []byte {
	definitions := converter.GetState[map[string]int](ctx, stateKeyLinkDefinitions)
	if len(definitions) == 0 {
		return content
	}

	lines := make([]string, len(definitions))
	for destination, index := range definitions {
		lines[index-1] = "[" + strconv.Itoa(index) + "]: " + destination
	}

	content = bytes.TrimSpace(content)
	content = append(content, "\n\n"...)
	return append(content, strings.Join(lines, "\n")...)
}

func (c *commonmark) renderLink(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	ctx = ctx.WithValue("is_inside_link", true)

	href := dom.GetAttributeOr(n, "href", "")

	href = strings.TrimSpace(href)
	href = ctx.AssembleAbsoluteURL(ctx, "a", href)

	if href == "" && c.config.LinkEmptyHrefBehavior == LinkBehaviorSkip {
		// There is *no href* for the link. Now we have two options:
		// Continue rendering as a link OR skip to let other renderers take over.
		return converter.RenderTryNext
	}

	title := dom.GetAttributeOr(n, "title", "")
	title = newlineReplacer.Replace(title)

	l := &link{
		Node:  n,
		href:  href,
		title: title,
	}

	var buf bytes.Buffer
	ctx.RenderChildNodes(ctx, &buf, n)
	content := buf.Bytes()

	if len(bytes.TrimSpace(content)) == 0 && c.config.LinkEmptyContentBehavior == LinkBehaviorSkip {
		// There is *no content* inside the link. Now we have two options:
		// Continue rendering as a link OR skip to let other renderers take over.
		return converter.RenderTryNext
	}

	if l.href == "" {
		// A link without href is valid, like e.g. [text]()
		// But a title would make it invalid.
		l.title = ""
	}

	leftExtra, trimmed, rightExtra := textutils.SurroundingSpaces(content)

	// Note: We don't want to use `TrimUnnecessaryHardLineBreaks` here,
	// since `EscapeMultiLine` also takes care of newlines.
	trimmed = textutils.TrimConsecutiveNewlines(trimmed)
	trimmed = textutils.EscapeMultiLine(trimmed)

	l.before = leftExtra
	l.content = trimmed
	l.after = rightExtra

	// Note: A definition without a url is not valid
	if c.LinkStyle == LinkStyleReferencedIndex && l.href != "" {
		return c.renderLinkReferencedIndex(ctx, w, l)
	}
	return c.renderLinkInlined(w, l)
}
