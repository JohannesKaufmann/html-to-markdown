package table

import (
	"reflect"
	"testing"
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
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			rows := (&tablePlugin{}).placeCells(tC.input)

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
