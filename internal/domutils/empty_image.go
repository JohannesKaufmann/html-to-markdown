package domutils

import (
	"context"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

func isEmptyImage(node *html.Node) bool {
	return dom.NodeName(node) == "img" &&
		strings.TrimSpace(dom.GetAttributeOr(node, "src", "")) == ""
}

// RemoveEmptyImages removes the images without a src, since there is nothing to display.
// Otherwise they would separate content that is actually next to each other.
//
// To support lazy loading (e.g. "data-src") the src needs to be set in an earlier PreRenderer.
func RemoveEmptyImages(ctx context.Context, doc *html.Node) {
	images := dom.FindAllNodes(doc, isEmptyImage)
	if len(images) == 0 {
		return
	}

	for _, image := range images {
		dom.RemoveNode(image)
	}

	// The text before and after the image is now next to each other
	MergeAdjacentTextNodes(doc)
}
