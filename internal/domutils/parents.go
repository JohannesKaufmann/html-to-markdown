package domutils

import (
	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// CollectParents returns all the elements that contain a matching node.
func CollectParents(doc *html.Node, matchFn func(*html.Node) bool) map[*html.Node]bool {
	parents := make(map[*html.Node]bool)
	for _, node := range dom.FindAllNodes(doc, matchFn) {
		for p := node.Parent; p != nil && !parents[p]; p = p.Parent {
			parents[p] = true
		}
	}
	return parents
}
