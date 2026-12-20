package domutils

import (
	"strings"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// CollectCodeBlock returns the content and the language of a code block (e.g. a pre tag).
//
// The content is collected with CollectCodeText. One trailing newline is removed,
// since that is just the end of the last line.
func CollectCodeBlock(n *html.Node) (code string, language string) {
	code = CollectCodeText(n)
	code = strings.TrimSuffix(code, "\n")

	return code, getCodeLanguage(n)
}

// CollectCodeText returns the text of a code block (e.g. a pre tag) with all tags removed.
//
// The lines are kept as the browser would show them:
//   - a br tag ends the line
//   - block tags (div, p) are on their own line
//   - some websites use one code tag per line (and use css to display them as blocks),
//     so a code tag that directly follows another code tag starts on a new line.
//
// Comments, style, script and textarea tags are removed.
// All the text (spaces, tabs, newlines) is kept exactly as it is.
func CollectCodeText(n *html.Node) string {
	c := codeCollector{}
	c.walk(n)
	return c.buf.String()
}

type codeCollector struct {
	buf strings.Builder

	// The previous block has ended, so the next content needs to start on a new line.
	pendingNewline bool
}

// ensureNewline makes sure that the next content starts on a new line.
func (c *codeCollector) ensureNewline() {
	c.pendingNewline = false

	s := c.buf.String()
	if s != "" && !strings.HasSuffix(s, "\n") {
		c.buf.WriteString("\n")
	}
}

func (c *codeCollector) walk(n *html.Node) {
	switch n.Type {
	case html.TextNode:
		if c.pendingNewline {
			c.ensureNewline()
		}
		c.buf.WriteString(n.Data)
		return
	case html.ElementNode, html.DocumentNode:
		// continue below
	default:
		// e.g. comments
		return
	}

	switch n.Data {
	case "style", "script", "textarea":
		return

	case "br":
		if c.pendingNewline {
			c.ensureNewline()
		}
		c.buf.WriteString("\n")
		return

	case "div", "p":
		c.ensureNewline()
		c.walkChildren(n)

		// A br at the end of a block does not add another line.
		c.pendingNewline = true
		return

	case "code":
		if prev := n.PrevSibling; prev != nil && prev.Type == html.ElementNode && prev.Data == "code" {
			c.ensureNewline()
		}
	}

	c.walkChildren(n)
}

func (c *codeCollector) walkChildren(n *html.Node) {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		c.walk(child)
	}
}

// getCodeLanguage returns the language from the class of the first pre or code tag,
// e.g. "language-go" or "lang-go".
func getCodeLanguage(startNode *html.Node) string {
	var language string

	var find func(n *html.Node)
	find = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "pre" || n.Data == "code") {
			for _, class := range dom.GetClasses(n) {
				lang, ok := strings.CutPrefix(class, "language-")
				if !ok {
					lang, ok = strings.CutPrefix(class, "lang-")
				}

				// A backtick would break the code fence.
				if ok && lang != "" && !strings.Contains(lang, "`") {
					language = lang
					return
				}
			}
		}

		for child := n.FirstChild; child != nil && language == ""; child = child.NextSibling {
			find(child)
		}
	}
	find(startNode)

	return language
}
