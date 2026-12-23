package domutils

import (
	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// nextIgnoringSpan returns the node that directly follows. A span has no special meaning,
// so the node can also be outside of the span that ends here.
func nextIgnoringSpan(node *html.Node) *html.Node {
	for node.NextSibling == nil {
		if node.Parent == nil || dom.NodeName(node.Parent) != "span" {
			return nil
		}
		node = node.Parent
	}
	return node.NextSibling
}

func collectAdjacentNodes(startNode *html.Node, matchFn func(a, b *html.Node) bool) []*html.Node {
	var collectedNodes []*html.Node

	node := nextIgnoringSpan(startNode)
	for node != nil {
		if dom.NodeName(node) == "span" {
			if node.FirstChild != nil {
				node = node.FirstChild
			} else {
				node = nextIgnoringSpan(node)
			}
		} else if matchFn(startNode, node) {
			collectedNodes = append(collectedNodes, node)
			node = nextIgnoringSpan(node)
		} else {
			// Return the collected nodes
			return collectedNodes
		}
	}

	return collectedNodes
}

func mergeChildren(destinationNode *html.Node, nodes ...*html.Node) {
	for _, node := range nodes {
		// We move all the children to the `destinationNode`.
		children := dom.AllChildNodes(node)
		for _, child := range children {
			dom.RemoveNode(child)
			destinationNode.AppendChild(child)
		}
		dom.RemoveNode(node)
	}
}

// MergeAdjacent merges the elements that directly follow each other into the first one.
// The `matchFn` decides if the first element should be merged with the other element.
func MergeAdjacent(doc *html.Node, matchFn func(a, b *html.Node) bool) {
	node := doc

	for node != nil {
		// Only for the relevant elements we need to look at what follows
		if matchFn(node, node) {
			nextNodes := collectAdjacentNodes(node, matchFn)

			mergeChildren(node, nextNodes...)
		}

		node = dom.GetNextNeighborElement(node)
	}
}

// - - - - - - - - //

func MergeAdjacentTextNodes(n *html.Node) {
	if n == nil {
		return
	}

	var prev *html.Node
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if c.Type == html.TextNode && prev != nil && prev.Type == html.TextNode {
			// Combine adjacent text nodes
			prev.Data += c.Data
			n.RemoveChild(c)
		} else {
			MergeAdjacentTextNodes(c)
			prev = c
		}
		c = next
	}
}
