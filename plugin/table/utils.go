package table

import (
	"slices"
	"strconv"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/rivo/uniseg"
	"golang.org/x/net/html"
)

// The content should be at least 1 character wide.
// This also ensures that the table is correctly *recognized* as a markdown table.
const defaultCellWidth = 1

// cellWidth returns how many columns the content occupies when displayed
// with a monospace font. This differs from the number of runes for e.g.
// CJK characters & emojis (2 columns) or combining characters (0 columns).
func cellWidth(cell []byte) int {
	// Fast path: Printable ASCII is always one column per byte.
	isPrintableASCII := true
	for _, b := range cell {
		if b < 0x20 || b > 0x7E {
			isPrintableASCII = false
			break
		}
	}
	if isPrintableASCII {
		return len(cell)
	}

	return uniseg.StringWidth(string(cell))
}

// The columns are only aligned up to this width. Otherwise one very
// long cell would add a lot of spaces to all the other rows.
const maxAlignedWidth = 200

func calculateMaxCounts(rows [][]*cell) []int {
	maxCounts := make([]int, 0)

	for _, cells := range rows {
		for index, cell := range cells {
			count := min(cell.width, maxAlignedWidth)

			if index >= len(maxCounts) {
				maxCounts = append(maxCounts, defaultCellWidth)
			}
			currentMax := maxCounts[index]
			if count > currentMax {
				maxCounts[index] = count
			}
		}
	}
	return maxCounts
}

// parseSpan reads the number at the start of a colspan or rowspan. Like in the browser,
// everything after the number is ignored (e.g. "2 " or "2.9") and the default is 1.
func parseSpan(val string) int {
	val = strings.TrimLeft(val, " \t\n\f\r")
	val = strings.TrimPrefix(val, "+")

	digits := val[:len(val)-len(strings.TrimLeft(val, "0123456789"))]
	if digits == "" {
		return 1
	}

	// The only possible error is a number that is too large.
	// We then get the largest int, which is limited afterwards.
	num, _ := strconv.Atoi(digits)
	return num
}

func isEmptyRow(cells []*cell) bool {
	for _, cell := range cells {
		if len(cell.content) > 0 {
			return false
		}
	}
	return true
}
func removeEmptyRows(rows [][]*cell) [][]*cell {
	index := 0
	filteredRows := slices.DeleteFunc(rows, func(cells []*cell) bool {
		if index == 0 {
			index++
			return false // Always keep the first row (the header row)
		} else {
			index++
		}

		return isEmptyRow(cells)
	})

	if len(filteredRows) == 1 && isEmptyRow(filteredRows[0]) {
		// If all the rows are empty (including the header row)
		// then the table is completely empty...
		return nil
	}

	return filteredRows
}

func removeFirstRowIfEmpty(rows [][]*cell) [][]*cell {
	if len(rows) > 0 && isEmptyRow(rows[0]) {
		// The first row (the header row) is empty. So lets remove it...
		return slices.Delete(rows, 0, 1)
	}

	return rows
}

// findAllInTable is like dom.FindAllNodes but does not go into nested tables.
// The rows & cells of a nested table belong to the nested table.
func findAllInTable(node *html.Node, matchFn func(n *html.Node) bool) []*html.Node {
	var found []*html.Node

	var walk func(n *html.Node, isInsideTable bool)
	walk = func(n *html.Node, isInsideTable bool) {
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if matchFn(child) {
				found = append(found, child)

				// Everything inside is already part of its content.
				continue
			}
			if dom.NodeName(child) == "table" {
				if isInsideTable {
					// This is a nested table, so we skip it.
					continue
				}
				walk(child, true)
				continue
			}
			walk(child, isInsideTable)
		}
	}
	walk(node, isInsideTable(node))

	return found
}

// findFirstInTable is like dom.FindFirstNode but does not go into nested tables.
func findFirstInTable(node *html.Node, matchFn func(n *html.Node) bool) *html.Node {
	found := findAllInTable(node, matchFn)
	if len(found) == 0 {
		return nil
	}
	return found[0]
}

// isInsideTable reports whether the node is a table or inside of a table.
func isInsideTable(node *html.Node) bool {
	for n := node; n != nil; n = n.Parent {
		if dom.NodeName(n) == "table" {
			return true
		}
	}
	return false
}
