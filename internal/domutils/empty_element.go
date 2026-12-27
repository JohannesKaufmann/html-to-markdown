package domutils

import (
	"context"
	"slices"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// RemoveEmptyElements removes the matching elements that have no content, e.g. <i></i>
// Otherwise they would separate content that is actually next to each other.
func RemoveEmptyElements(ctx context.Context, doc *html.Node, matchFn func(*html.Node) bool) {
	nodes := dom.FindAllNodes(doc, matchFn)

	// By going backwards the children come before their parents. So an element
	// that only contains empty elements is also removed.
	var removed bool
	for _, node := range slices.Backward(nodes) {
		if node.FirstChild == nil {
			dom.RemoveNode(node)
			removed = true
		}
	}

	if removed {
		// The text before and after the element is now next to each other
		MergeAdjacentTextNodes(doc)
	}
}
