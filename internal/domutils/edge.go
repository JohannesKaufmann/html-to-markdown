package domutils

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// isTextOnly is true for elements that have no syntax of their own at the edges,
// so that their text ends up directly next to the surrounding text (e.g. a span).
//
// The other formatting elements (e.g. strong) are also included.
func isTextOnly(node *html.Node) bool {
	name := dom.NodeName(node)

	switch name {
	case "a", "img", "br",
		"code", "var", "samp", "kbd", "tt",
		"svg", "video", "audio", "canvas", "object", "embed", "iframe":
		return false
	case "font", "source":
		return true
	}
	return dom.NameIsInlineNode(name)
}

// isEmptyImage is true for images without a src (e.g. because of lazy loading).
// Those are not rendered.
func isEmptyImage(node *html.Node) bool {
	return dom.NodeName(node) == "img" &&
		strings.TrimSpace(dom.GetAttributeOr(node, "src", "")) == ""
}

func isNotTextOnly(node *html.Node) bool {
	return !isTextOnly(node)
}

// findEdge returns the outermost content on that side of the node (including the node itself).
// That is either a non-empty text or the first element that matches `isEdge`.
func findEdge(node *html.Node, s side, isEdge func(*html.Node) bool) *html.Node {
	switch node.Type {
	case html.TextNode:
		if node.Data == "" {
			return nil
		}
		return node
	case html.CommentNode:
		return nil
	}

	if isEmptyImage(node) {
		return nil
	}
	if isEdge(node) {
		return node
	}
	return findChildEdge(node, s, isEdge)
}

// findChildEdge is like `findEdge` but only looks at the children.
func findChildEdge(node *html.Node, s side, isEdge func(*html.Node) bool) *html.Node {
	for child := childOn(node, s); child != nil; child = siblingOn(child, s.opposite()) {
		if edge := findEdge(child, s, isEdge); edge != nil {
			return edge
		}
	}
	return nil
}

// findNeighbor returns the content that is directly outside of the node. That is
// either a non-empty text or an element with its own syntax (e.g. a link).
//
// It is nil if there is nothing next to it, for example at the end of the paragraph.
func findNeighbor(node *html.Node, s side) *html.Node {
	for {
		for sibling := siblingOn(node, s); sibling != nil; sibling = siblingOn(sibling, s) {
			if edge := findEdge(sibling, s.opposite(), isNotTextOnly); edge != nil {
				return edge
			}
		}

		// The neighbor can also be outside of the parent, but not
		// if the parent ends there (e.g. a paragraph or the "]" of a link).
		if node.Parent == nil || !isTextOnly(node.Parent) {
			return nil
		}
		node = node.Parent
	}
}

// touchesWord checks if there is a character directly outside of the node that
// is neither whitespace nor punctuation, e.g. the "p" in "<b>Note:</b>please".
func touchesWord(node *html.Node, s side) bool {
	neighbor := findNeighbor(node, s)
	if neighbor == nil || neighbor.Type != html.TextNode {
		return false
	}
	return isWordRune(runeOn(neighbor.Data, s.opposite()))
}

// isWordRune is true for everything that is not whitespace or punctuation.
//
// Non-ASCII symbols (e.g. "€") are only punctuation since version 0.31 of the
// CommonMark spec. GitHub for example does not treat them as punctuation. So to be
// recognized everywhere, we can't rely on them.
func isWordRune(r rune) bool {
	if r < utf8.RuneSelf && unicode.IsSymbol(r) {
		return false
	}
	return !unicode.IsSpace(r) && !unicode.IsPunct(r)
}

// isPunctuationRune is true for everything that is punctuation in at least one
// version of the CommonMark spec. For the symbols see `isWordRune`.
func isPunctuationRune(r rune) bool {
	return unicode.IsPunct(r) || unicode.IsSymbol(r)
}
