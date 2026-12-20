package table

import (
	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

func selectHeaderRowNode(node *html.Node) *html.Node {
	thead := findFirstInTable(node, func(n *html.Node) bool {
		return dom.NodeName(n) == "thead"
	})
	if thead != nil {
		firstTr := findFirstInTable(thead, func(n *html.Node) bool {
			return dom.NodeName(n) == "tr"
		})
		if firstTr != nil {
			// YEAH we found the "tr" inside the "thead"
			return firstTr
		}
	}

	firstTh := findFirstInTable(node, func(n *html.Node) bool {
		return dom.NodeName(n) == "th"
	})
	if firstTh != nil {
		// YEAH we found the "th"
		return firstTh.Parent
	}

	return nil
}
func selectNormalRowNodes(tableNode *html.Node, selectedHeaderRowNode *html.Node) []*html.Node {
	// Note: The rows of a nested table belong to the nested table.
	return findAllInTable(tableNode, func(node *html.Node) bool {
		// We want to make sure to not select the header row a *second* time.
		return dom.NodeName(node) == "tr" && node != selectedHeaderRowNode
	})
}
