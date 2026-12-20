package table

import (
	"slices"
	"strconv"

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

func calculateMaxCounts(rows [][][]byte) []int {
	maxCounts := make([]int, 0)

	for _, cells := range rows {
		for index, cell := range cells {
			count := cellWidth(cell)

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

func fillUpRows(rows [][][]byte, maxColumnCount int) [][][]byte {

	for i, cells := range rows {
		missingCells := maxColumnCount - len(cells)
		for range missingCells {
			rows[i] = append(rows[i], []byte(""))
		}
	}

	return rows
}

func getNumberAttributeOr(node *html.Node, key string, fallback int) int {
	val, ok := dom.GetAttribute(node, key)
	if !ok {
		return fallback
	}
	num, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	if num < 1 {
		return fallback
	}

	return num
}

type modification struct {
	y    int
	x    int
	data []byte
}

func calculateModifications(currentRowIndex, currentColIndex, rowSpan, colSpan int, data []byte) []modification {

	mods := make([]modification, 0)

	if colSpan <= 1 && rowSpan <= 1 {
		// No modification is needed
		return mods
	}

	// Calculate modifications for colspan
	for dx := 1; dx < colSpan; dx++ {
		// Add modifications for the same row
		mods = append(mods, modification{
			y:    currentRowIndex,
			x:    currentColIndex + dx,
			data: data,
		})
	}

	// Calculate modifications for subsequent rows
	if rowSpan > 1 {
		for dy := 1; dy < rowSpan; dy++ {
			for dx := 0; dx < colSpan; dx++ {
				mods = append(mods, modification{
					y:    currentRowIndex + dy,
					x:    currentColIndex + dx,
					data: data,
				})
			}
		}
	}

	return mods
}

func applyGroupedModifications(contents [][][]byte, groupedMods [][]modification) [][][]byte {
	// By applying the modifications in reverse we correctly
	// handle overlapping modifications.
	slices.Reverse(groupedMods)

	for _, mods := range groupedMods {
		contents = applyModifications(contents, mods)
	}

	return contents
}

func applyModifications(contents [][][]byte, mods []modification) [][][]byte {
	for _, mod := range mods {
		// Grow on the y axis
		contents = growSlice(contents, mod.y, nil)

		// Grow on the x axis
		// (Note: we only grow x-1 since `Insert` takes care of the rest)
		contents[mod.y] = growSlice(contents[mod.y], mod.x-1, nil)

		// Now we can do our change:
		contents[mod.y] = slices.Insert(contents[mod.y], mod.x, mod.data)
	}

	return contents
}

// growSlice ensures the slice has enough capacity to access the given index.
func growSlice[T any](contents []T, index int, placeholderVal T) []T {
	// Calculate the required growth
	currentLen := len(contents)
	if index < currentLen {
		return contents
	}

	growBy := index - currentLen + 1

	// Grow the slice by appending values
	for range growBy {
		contents = append(contents, placeholderVal)
	}

	return contents
}

func isEmptyRow(cells [][]byte) bool {
	for _, cell := range cells {
		if len(cell) > 0 {
			return false
		}
	}
	return true
}
func removeEmptyRows(rows [][][]byte) [][][]byte {
	index := 0
	filteredRows := slices.DeleteFunc(rows, func(cells [][]byte) bool {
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

func removeFirstRowIfEmpty(rows [][][]byte) [][][]byte {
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
