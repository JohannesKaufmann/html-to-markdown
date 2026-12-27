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

// maxWrapperDepth is how many ancestors of the code block are checked for the language.
// Some libraries put the language on a wrapper, e.g. Jekyll:
//
//	<div class="language-go highlighter-rouge"><div class="highlight"><pre>
const maxWrapperDepth = 3

// An element with a longer class or more attributes is not a wrapper of a code block.
const (
	maxWrapperClassLength = 1000
	maxWrapperAttributes  = 100
)

// getCodeLanguage returns the language of a code block.
//
// The first pre or code tag with a language wins:
//   - class "language-go" or "lang-go" (e.g. highlight.js, Prism, prettify)
//   - attribute data-lang="go" or data-language="go" (e.g. Hugo, Astro, rehype-pretty-code)
//   - class "highlight go" or "sourceCode go" (e.g. Pandoc)
//   - class "brush: go" (e.g. MDN, SyntaxHighlighter)
//
// Otherwise the wrappers around the code block are checked:
//   - class "language-go" (e.g. VitePress, MkDocs, Jekyll)
//   - class "highlight go" (e.g. Hexo)
//   - class "highlight-source-go" (GitHub)
//   - class "highlight-go notranslate" (Sphinx)
//
// A "lang-" class on a wrapper is ignored, since websites also use it
// for the natural language of the content (e.g. "lang-en").
func getCodeLanguage(startNode *html.Node) string {
	if lang := findLanguageOfCode(startNode); lang != "" {
		return lang
	}

	node := startNode.Parent
	for depth := 0; node != nil && depth < maxWrapperDepth; depth++ {
		if lang := getLanguageOfWrapper(node); lang != "" {
			return lang
		}
		node = node.Parent
	}
	return ""
}

// findLanguageOfCode returns the language of the first pre or code tag
// (including the start node itself) that has a language.
func findLanguageOfCode(n *html.Node) string {
	if name := dom.NodeName(n); name == "pre" || name == "code" {
		if lang := getLanguageOfCode(n); lang != "" {
			return lang
		}
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if lang := findLanguageOfCode(child); lang != "" {
			return lang
		}
	}
	return ""
}

func getLanguageOfCode(n *html.Node) string {
	for _, class := range dom.GetClasses(n) {
		if lang, ok := strings.CutPrefix(class, "language-"); ok && isValidLanguage(lang) {
			return lang
		}
		if lang, ok := strings.CutPrefix(class, "lang-"); ok && isValidLanguage(lang) {
			return lang
		}
	}
	for _, key := range []string{"data-lang", "data-language"} {
		if lang := dom.GetAttributeOr(n, key, ""); isValidLanguage(lang) {
			return lang
		}
	}
	if lang := getLanguageOfBrush(n); lang != "" {
		return lang
	}
	return getLanguageOfClassPair(n)
}

// getLanguageOfBrush returns the language of a class like
// "brush: go notranslate" (MDN) or "brush: go; gutter: false" (SyntaxHighlighter).
func getLanguageOfBrush(n *html.Node) string {
	_, params, _ := strings.Cut(dom.GetAttributeOr(n, "class", ""), "brush:")

	lang, _, _ := strings.Cut(strings.TrimSpace(params), " ")
	lang, _, _ = strings.Cut(lang, ";")
	if !isValidLanguage(lang) {
		return ""
	}
	return lang
}

func getLanguageOfWrapper(n *html.Node) string {
	if len(n.Attr) > maxWrapperAttributes || len(dom.GetAttributeOr(n, "class", "")) > maxWrapperClassLength {
		return ""
	}

	for _, class := range dom.GetClasses(n) {
		if lang, ok := strings.CutPrefix(class, "language-"); ok && isValidLanguage(lang) {
			return lang
		}
		if lang, ok := strings.CutPrefix(class, "highlight-source-"); ok && isValidLanguage(lang) {
			return lang
		}
	}
	if lang := getLanguageOfSphinx(n); lang != "" {
		return lang
	}
	return getLanguageOfClassPair(n)
}

// getLanguageOfSphinx returns the language of exactly the classes "highlight-go notranslate".
func getLanguageOfSphinx(n *html.Node) string {
	classes := dom.GetClasses(n)
	if len(classes) != 2 || classes[1] != "notranslate" {
		return ""
	}

	lang, ok := strings.CutPrefix(classes[0], "highlight-")
	if !ok || lang == "default" || lang == "none" || !isValidLanguage(lang) {
		return ""
	}
	return lang
}

// getLanguageOfClassPair returns the language of exactly two classes,
// e.g. "highlight go" (Hexo) or "sourceCode go" (Pandoc).
func getLanguageOfClassPair(n *html.Node) string {
	classes := dom.GetClasses(n)
	if len(classes) != 2 {
		return ""
	}
	if classes[0] != "highlight" && classes[0] != "sourceCode" {
		return ""
	}
	if !isValidLanguage(classes[1]) {
		return ""
	}
	return classes[1]
}

func isValidLanguage(lang string) bool {
	if lang == "" {
		return false
	}
	// A backtick would break the code fence and
	// a space would end the language in the info string.
	return !strings.ContainsAny(lang, "` \t\n\r")
}
