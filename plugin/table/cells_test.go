package table

import (
	"reflect"
	"testing"

	"golang.org/x/net/html"
)

func TestPlaceCells(t *testing.T) {
	newCell := func(content string, rowSpan, colSpan int) *cell {
		return &cell{content: []byte(content), rowSpan: rowSpan, colSpan: colSpan}
	}

	testCases := []struct {
		desc     string
		input    [][]*cell
		expected [][]string
	}{
		{
			desc:     "without any spans",
			input:    [][]*cell{{newCell("A", 1, 1), newCell("B", 1, 1)}, {newCell("C", 1, 1)}},
			expected: [][]string{{"A", "B"}, {"C"}},
		},
		{
			desc:     "row without any cells",
			input:    [][]*cell{nil, {newCell("A", 1, 1)}},
			expected: [][]string{{}, {"A"}},
		},
		{
			desc:     "rowspan moves the cell to the right",
			input:    [][]*cell{{newCell("A", 2, 1), newCell("B", 1, 1)}, {newCell("C", 1, 1)}},
			expected: [][]string{{"A", "B"}, {"", "C"}},
		},
		{
			desc:     "colspan moves the cell to the right",
			input:    [][]*cell{{newCell("A", 1, 2), newCell("B", 1, 1)}, {newCell("C", 1, 1), newCell("D", 1, 1), newCell("E", 1, 1)}},
			expected: [][]string{{"A", "", "B"}, {"C", "D", "E"}},
		},
		{
			desc:     "unused columns",
			input:    [][]*cell{{newCell("A", 1, 3), newCell("B", 1, 1)}, {newCell("C", 1, 3), newCell("D", 1, 1)}},
			expected: [][]string{{"A", "B"}, {"C", "D"}},
		},
		{
			desc:     "free spot between the cells",
			input:    [][]*cell{{newCell("A", 1, 1), newCell("B", 1, 1), newCell("C", 2, 1)}, {newCell("D", 1, 1)}},
			expected: [][]string{{"A", "B", "C"}, {"D", "", ""}},
		},
		{
			desc:     "rowspan and colspan overlap",
			input:    [][]*cell{{newCell("A", 1, 1), newCell("B", 2, 1), newCell("C", 1, 1)}, {newCell("D", 1, 2), newCell("E", 1, 1)}},
			expected: [][]string{{"A", "B", "C"}, {"D", "", "E"}},
		},
		{
			desc: "rowspans that start in different rows",
			input: [][]*cell{
				{newCell("A", 1, 1), newCell("B", 1, 1), newCell("C", 3, 1)},
				{newCell("D", 2, 1), newCell("E", 1, 1), newCell("F", 1, 1)},
				{newCell("G", 1, 1), newCell("H", 1, 1)},
			},
			expected: [][]string{{"A", "B", "C"}, {"D", "E", "", "F"}, {"", "G", "", "H"}},
		},
		{
			desc: "colspan covers multiple rowspans",
			input: [][]*cell{
				{newCell("A", 1, 1), newCell("B", 2, 1), newCell("C", 2, 1), newCell("D", 1, 1)},
				{newCell("E", 1, 4), newCell("F", 1, 1)},
			},
			expected: [][]string{{"A", "B", "C", "D"}, {"E", "", "", "", "F"}},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			rows, ok := (&tablePlugin{}).placeCells(tC.input)
			if !ok {
				t.Fatal("expected the table to not be too large")
			}

			actual := make([][]string, len(rows))
			for i, cells := range rows {
				actual[i] = []string{}
				for _, c := range cells {
					actual[i] = append(actual[i], string(c.content))
				}
			}
			if !reflect.DeepEqual(actual, tC.expected) {
				t.Errorf("expected %q but got %q", tC.expected, actual)
			}
		})
	}
}

func TestPlaceCells_TooLarge(t *testing.T) {
	newRows := func(rowCount, columnCount, rowSpan, colSpan int) [][]*cell {
		rows := make([][]*cell, rowCount)
		for range columnCount {
			rows[0] = append(rows[0], &cell{rowSpan: rowSpan, colSpan: colSpan})
		}
		return rows
	}

	// Every row has a cell that also covers the cells from the rows above.
	var overlapping [][]*cell
	for i := 900; i > 0; i-- {
		overlapping = append(overlapping, []*cell{
			{rowSpan: 1, colSpan: i},
			{rowSpan: i, colSpan: 1000},
		})
	}

	testCases := []struct {
		desc     string
		input    [][]*cell
		expected bool
	}{
		{desc: "many rows", input: newRows(10_000, 10, 1, 1), expected: true},
		{desc: "large colspan", input: newRows(10_000, 1, 1, 1000), expected: true},
		{desc: "many rows and many columns", input: newRows(2_000, 2_000, 1, 1), expected: false},
		{desc: "many rows and many columns with rowspan", input: newRows(2_000, 2_000, 2_000, 1), expected: false},
		{desc: "many columns with colspan", input: newRows(1, 2_000, 1, 1000), expected: true},
		{desc: "large colspan and rowspan", input: newRows(1_000, 20, 1_000, 1000), expected: true},
		{desc: "many cells that overlap", input: overlapping, expected: false},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			_, ok := (&tablePlugin{}).placeCells(tC.input)
			if ok != tC.expected {
				t.Errorf("expected %v but got %v", tC.expected, ok)
			}
		})
	}
}

func TestGetSpan(t *testing.T) {
	testCases := []struct {
		value   string
		colSpan int
		rowSpan int // there are 5 rows left
	}{
		{value: "2", colSpan: 2, rowSpan: 2},
		{value: " 2", colSpan: 2, rowSpan: 2},
		{value: "\n\t2", colSpan: 2, rowSpan: 2},
		{value: "2 ", colSpan: 2, rowSpan: 2},
		{value: "+2", colSpan: 2, rowSpan: 2},
		{value: "02", colSpan: 2, rowSpan: 2},
		{value: "2.9", colSpan: 2, rowSpan: 2},
		{value: "2px", colSpan: 2, rowSpan: 2},

		{value: "", colSpan: 1, rowSpan: 1},
		{value: "two", colSpan: 1, rowSpan: 1},
		{value: "-2", colSpan: 1, rowSpan: 1},

		{value: "0", colSpan: 1, rowSpan: 5},
		{value: "1001", colSpan: 1000, rowSpan: 5},
		{value: "99999999999999999999", colSpan: 1000, rowSpan: 5},
	}
	for _, tC := range testCases {
		t.Run(tC.value, func(t *testing.T) {
			cellNode := &html.Node{
				Attr: []html.Attribute{
					{Key: "colspan", Val: tC.value},
					{Key: "rowspan", Val: tC.value},
				},
			}
			if actual := getColSpan(cellNode); actual != tC.colSpan {
				t.Errorf("expected colspan %d but got %d", tC.colSpan, actual)
			}
			if actual := getRowSpan(cellNode, 5); actual != tC.rowSpan {
				t.Errorf("expected rowspan %d but got %d", tC.rowSpan, actual)
			}
		})
	}
}
