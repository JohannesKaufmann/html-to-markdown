package domutils

import (
	"context"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"golang.org/x/net/html"
)

func setAttribute(node *html.Node, key string, value string) {
	for i := range node.Attr {
		if node.Attr[i].Key == key {
			node.Attr[i].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}

func isDataURI(url string) bool {
	url = strings.ToLower(strings.TrimSpace(url))
	return strings.HasPrefix(url, "data:")
}

func isImageWithoutURL(node *html.Node) bool {
	return isEmptyImage(node) ||
		dom.NodeName(node) == "img" && isDataURI(dom.GetAttributeOr(node, "src", ""))
}

// UseImageSrcset sets the src to the largest image of the srcset,
// if the src is empty or just contains an inline image (often a placeholder).
//
// That is also what the browser would display. But it chooses based
// on the screen size, which we don't know.
func UseImageSrcset(ctx context.Context, doc *html.Node) {
	for _, image := range dom.FindAllNodes(doc, isImageWithoutURL) {
		srcset := dom.GetAttributeOr(image, "srcset", "")

		url := textutils.LargestSrcsetURL(srcset)
		if url == "" || isDataURI(url) {
			continue
		}
		setAttribute(image, "src", url)
	}
}
