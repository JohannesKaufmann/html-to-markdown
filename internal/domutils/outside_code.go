package domutils

import (
	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// findOutsideCode returns the matching nodes, with the parents before their children.
// The content of code is skipped, since it is displayed exactly as it is.
func findOutsideCode(doc *html.Node, matchFn func(*html.Node) bool) []*html.Node {
	var nodes []*html.Node

	var finder func(*html.Node)
	finder = func(node *html.Node) {
		switch dom.NodeName(node) {
		case "pre", "code", "var", "samp", "kbd", "tt":
			return
		}

		if matchFn(node) {
			nodes = append(nodes, node)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			finder(child)
		}
	}
	finder(doc)

	return nodes
}
