package table

import (
	"slices"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// selectSections returns the rows of every section, in the same order as in the browser:
// The first <thead> is always at the top and the first <tfoot> is always at the bottom.
func selectSections(tableNode *html.Node) [][]*html.Node {
	var header, footer []*html.Node
	var sections [][]*html.Node

	for _, rowNodes := range groupByParent(selectRowNodes(tableNode)) {
		name := dom.NodeName(rowNodes[0].Parent)
		if name == "thead" && header == nil {
			header = rowNodes
		} else if name == "tfoot" && footer == nil {
			footer = rowNodes
		} else {
			sections = append(sections, rowNodes)
		}
	}

	if header != nil {
		sections = slices.Insert(sections, 0, header)
	}
	if footer != nil {
		sections = append(sections, footer)
	}
	return sections
}

func groupByParent(nodes []*html.Node) [][]*html.Node {
	var groups [][]*html.Node
	for i, node := range nodes {
		if i == 0 || node.Parent != nodes[i-1].Parent {
			groups = append(groups, nil)
		}
		last := len(groups) - 1
		groups[last] = append(groups[last], node)
	}
	return groups
}

// selectRowNodes returns the rows of a table, but not the ones of a nested table.
func selectRowNodes(tableNode *html.Node) []*html.Node {
	return findAllInTable(tableNode, func(node *html.Node) bool {
		return dom.NodeName(node) == "tr"
	})
}

// selectCellNodes returns the cells of a row, but not the ones of a nested table.
func selectCellNodes(rowNode *html.Node) []*html.Node {
	return findAllInTable(rowNode, func(node *html.Node) bool {
		name := dom.NodeName(node)
		return name == "th" || name == "td"
	})
}

// isHeaderRow returns true if the row is inside the <thead> or has a <th>.
func isHeaderRow(rowNode *html.Node) bool {
	if dom.NodeName(rowNode.Parent) == "thead" {
		return true
	}
	return slices.ContainsFunc(selectCellNodes(rowNode), func(cellNode *html.Node) bool {
		return dom.NodeName(cellNode) == "th"
	})
}
