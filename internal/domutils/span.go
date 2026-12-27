package domutils

import (
	"context"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

func nameIsBlock(node *html.Node) bool {
	return dom.NameIsBlockNode(dom.NodeName(node))
}

func nameIsSpan(node *html.Node) bool {
	return dom.NodeName(node) == "span"
}

// RenameFakeSpans renames all "span" nodes to "div" if
// any block element is found as a child.
func RenameFakeSpans(ctx context.Context, doc *html.Node) {
	parents := CollectParents(doc, nameIsBlock)

	for _, span := range dom.FindAllNodes(doc, nameIsSpan) {
		if parents[span] {
			span.Data = "div"
		}
	}
}
