package table

import (
	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// A table with more cells than this is not readable as markdown anymore.
// This also counts the empty cells and the ones that are covered by a colspan or rowspan.
const maxTableCells = 1_000_000

// cell is a <td> or <th>
type cell struct {
	content []byte
	width   int
	align   string

	rowSpan, colSpan int
}

// placeCells moves the cells to the same position as in the browser: Every cell goes into the next
// free spot of its row and also covers the spots to the right (colspan) and below (rowspan).
//
//	<tr> <td rowspan="2">A</td> <td>B</td> </tr>
//	<tr>                        <td>C</td> </tr>
//
// So here [[A, B], [C]] becomes [[A, B], [A, C]].
//
// It returns false if the table is too large (see maxTableCells).
func (p *tablePlugin) placeCells(cellsPerRow [][]*cell) (rows [][]*cell, ok bool) {
	rows = make([][]*cell, len(cellsPerRow)) // nil is a free spot
	usedColumns := make(map[int]bool)        // the columns where at least one cell starts
	count := 0

	for y, cells := range cellsPerRow {
		x := 0
		for _, c := range cells {
			for x < len(rows[y]) && rows[y][x] != nil {
				x++
			}
			usedColumns[x] = true

			// What should be displayed in the other spots that the cell covers?
			// Exactly the same content OR nothing?
			covered := c
			if p.spanCellBehavior != SpanBehaviorMirror {
				covered = &cell{align: c.align}
			}

			for i := y; i < y+c.rowSpan; i++ {
				missing := max(x+c.colSpan-len(rows[i]), 0)
				count += missing
				if count > maxTableCells {
					return nil, false
				}

				rows[i] = append(rows[i], make([]*cell, missing)...)
				for j := x; j < x+c.colSpan; j++ {
					if rows[i][j] == nil {
						rows[i][j] = covered
					}
				}
			}
			rows[y][x] = c
		}
	}

	if len(rows)*len(usedColumns) > maxTableCells {
		return nil, false
	}
	return removeUnusedColumns(rows, usedColumns), true
}

// removeUnusedColumns removes the columns where no cell starts. They are just covered by
// a colspan (e.g. if every row has the same one), so the browser does not display them.
func removeUnusedColumns(rows [][]*cell, usedColumns map[int]bool) [][]*cell {
	for y, cells := range rows {
		row := make([]*cell, 0, min(len(cells), len(usedColumns)))
		for x, c := range cells {
			if !usedColumns[x] {
				continue
			}
			if c == nil {
				c = &cell{} // the spot is still free
			}
			row = append(row, c)
		}
		rows[y] = row
	}
	return rows
}

// getColSpan returns how many columns the cell covers.
// The browser also limits it to 1000 columns.
func getColSpan(cellNode *html.Node) int {
	colSpan := parseSpan(dom.GetAttributeOr(cellNode, "colspan", ""))
	return min(max(colSpan, 1), 1000)
}

// getRowSpan returns how many rows the cell covers.
//
// A cell can't reach out of its section (e.g. the <thead>)
// and rowspan="0" means until the end of the section.
func getRowSpan(cellNode *html.Node, rowsLeft int) int {
	rowSpan := parseSpan(dom.GetAttributeOr(cellNode, "rowspan", ""))
	if rowSpan == 0 {
		return rowsLeft
	}
	return min(rowSpan, rowsLeft)
}
