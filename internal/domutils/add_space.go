package domutils

import (
	"context"

	"golang.org/x/net/html"
)

// AddSpace adds a space outside of the formatting node if the syntax of
// an inner node would otherwise be between the delimiter and a word.
//
// For example "**`code`**text" is not recognized as bold, but "**`code`** text" is.
func AddSpace(ctx context.Context, doc *html.Node, isOuterNode, isInnerNode func(*html.Node) bool) {
	isEdge := func(node *html.Node) bool {
		return isInnerNode(node) || !isTextOnly(node)
	}

	for _, node := range findOutsideCode(doc, isOuterNode) {
		for _, s := range []side{sideStart, sideEnd} {
			edge := findChildEdge(node, s, isEdge)
			if edge != nil && isInnerNode(edge) && touchesWord(node, s) {
				insertTextOn(node, s, " ")
			}
		}
	}
}
