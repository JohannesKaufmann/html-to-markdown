package domutils

import (
	"context"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func nameIsImage(node *html.Node) bool {
	return dom.NodeName(node) == "img"
}

// findSingleImage returns the image, if there is no other image or text.
func findSingleImage(node *html.Node) *html.Node {
	images := dom.FindAllNodes(node, nameIsImage)
	if len(images) != 1 || strings.TrimSpace(dom.CollectText(node)) != "" {
		return nil
	}
	return images[0]
}

func isTrackingPixel(image *html.Node) bool {
	width := dom.GetAttributeOr(image, "width", "")
	height := dom.GetAttributeOr(image, "height", "")

	return width == "0" || width == "1" || height == "0" || height == "1"
}

// parseNoscript is needed since the html parser treats the content of a noscript as text.
func parseNoscript(noscript *html.Node) *html.Node {
	container := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}

	// If there is an error, the container just stays empty
	nodes, _ := html.ParseFragment(strings.NewReader(dom.CollectText(noscript)), container)
	for _, node := range nodes {
		container.AppendChild(node)
	}
	return container
}

// findNoscriptAfter returns the noscript that follows the image
// or that follows the wrapper around the image.
func findNoscriptAfter(image *html.Node) *html.Node {
	next := dom.NextSiblingElement(image)
	if next == nil && image.Parent != nil && findSingleImage(image.Parent) == image {
		next = dom.NextSiblingElement(image.Parent)
	}

	if next != nil && dom.NodeName(next) == "noscript" {
		return next
	}
	return nil
}

// UseNoscriptImages replaces images that don't have a url (often a placeholder)
// with the image from the noscript that follows. For example:
//
//	<img><noscript><img src="/cat.jpg"></noscript>
//
// The other noscript elements are ignored, since they often contain tracking pixels.
func UseNoscriptImages(ctx context.Context, doc *html.Node) {
	for _, image := range dom.FindAllNodes(doc, isImageWithoutURL) {
		noscript := findNoscriptAfter(image)
		if noscript == nil {
			continue
		}

		newImage := findSingleImage(parseNoscript(noscript))
		if newImage == nil || isTrackingPixel(newImage) {
			continue
		}

		dom.RemoveNode(newImage)
		dom.ReplaceNode(image, newImage)
	}
}
