package table

import (
	"maps"
	"slices"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// A table with more cells than this is not readable as markdown anymore.
// This also counts the empty cells and the ones that are covered by a colspan or rowspan.
const maxTableCells = 1_000_000

// cell is a <td> or <th>
type cell struct {
	content  []byte
	width    int
	align    string
	isHeader bool

	column           int // set by findColumns
	rowSpan, colSpan int
}

// endColumn is the first column after the cell.
func (c *cell) endColumn() int {
	return c.column + c.colSpan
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
	columns, ok := findColumns(cellsPerRow)
	if !ok {
		return nil, false
	}

	free := &cell{} // a spot without a cell
	count := 0

	rows = make([][]*cell, len(cellsPerRow))
	for y, cells := range cellsPerRow {
		for _, c := range cells {
			// What should be displayed in the other spots that the cell covers?
			// Exactly the same content OR nothing?
			covered := c
			if p.spanCellBehavior != SpanBehaviorMirror {
				covered = &cell{align: c.align}
			}

			start, _ := slices.BinarySearch(columns, c.column)
			end, _ := slices.BinarySearch(columns, c.endColumn())

			// Cells can overlap, so this can be more than the size of the table.
			count += (end - start) * c.rowSpan
			if count > maxTableCells {
				return nil, false
			}

			for i := y; i < y+c.rowSpan; i++ {
				for len(rows[i]) < end {
					rows[i] = append(rows[i], free)
				}
				for x := start; x < end; x++ {
					if rows[i][x] == free {
						rows[i][x] = covered
					}
				}
			}
			rows[y][start] = c
		}
	}
	return rows, true
}

// findColumns sets the column of every cell. Like in the browser, a cell goes into the
// next column that is not covered by a cell from the rows above (because of its rowspan).
//
// It returns the (sorted) columns where at least one cell starts. The others are just covered by
// a colspan (e.g. if every row has the same one), so the browser does not display them.
//
// It returns false if the table is too large (see maxTableCells).
func findColumns(cellsPerRow [][]*cell) (columns []int, ok bool) {
	type openCell struct {
		*cell
		endRow int
	}
	var open []openCell // the cells that reach down from the rows above, sorted by column

	usedColumns := make(map[int]bool)
	for y, cells := range cellsPerRow {
		open = slices.DeleteFunc(open, func(c openCell) bool { return c.endRow <= y })
		above := open

		column := 0
		for _, c := range cells {
			for len(above) > 0 && above[0].column <= column {
				column = max(column, above[0].endColumn())
				above = above[1:]
			}

			c.column = column
			column = c.endColumn()

			usedColumns[c.column] = true
			if len(usedColumns)*len(cellsPerRow) > maxTableCells {
				return nil, false
			}
			if c.rowSpan > 1 {
				open = append(open, openCell{cell: c, endRow: y + c.rowSpan})
			}
		}
		slices.SortFunc(open, func(a, b openCell) int { return a.column - b.column })
	}
	return slices.Sorted(maps.Keys(usedColumns)), true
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
