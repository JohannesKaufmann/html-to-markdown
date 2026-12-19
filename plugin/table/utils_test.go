package table

import (
	"reflect"
	"testing"
)

func TestCalculateMaxCounts(t *testing.T) {
	a := [][][]byte{
		{
			[]byte("Company A"),  //  9
			[]byte("Max Müller"), // 10 <--
			[]byte("Berlin"),     //  6 <--
		},
		{
			[]byte("Company Example"), // 15 <--
			[]byte("John Doe"),        //  8
			[]byte("Bonn"),            //  4
		},
		{
			[]byte("A"),
		},
	}

	output := calculateMaxCounts(a)
	expected := []int{15, 10, 6}

	if !reflect.DeepEqual(output, expected) {
		t.Errorf("expected %+v but got %v", expected, output)
	}
}
func TestFillUpRows(t *testing.T) {
	input := [][][]byte{
		{
			[]byte("Company A"),
			[]byte("Max Müller"),
			[]byte("Berlin"),
		},
		{
			[]byte("Company Example"),
			[]byte("John Doe"),
			[]byte("Bonn"),
		},
		{
			[]byte("A"),
			// <--
			// <--
		},
	}

	counts := calculateMaxCounts(input)
	t.Log("counts:", counts)

	// - - - - - - - - - - - - - - - - - - - - //
	maxColumnCount := len(counts)

	output := fillUpRows(input, maxColumnCount)
	expected := [][][]byte{
		{
			[]byte("Company A"),
			[]byte("Max Müller"),
			[]byte("Berlin"),
		},
		{
			[]byte("Company Example"),
			[]byte("John Doe"),
			[]byte("Bonn"),
		},
		{
			[]byte("A"),
			[]byte(""),
			[]byte(""),
		},
	}

	if !reflect.DeepEqual(output, expected) {
		t.Errorf("expected %+v but got %v", expected, output)
	}
}

func TestCalculateModifications(t *testing.T) {
	testCases := []struct {
		desc string

		currentRowIndex int
		currentColIndex int
		colSpan         int
		rowSpan         int

		expected []modification
	}{
		{
			desc: "no modifications needed #1",

			currentRowIndex: 0,
			currentColIndex: 0,
			colSpan:         1,
			rowSpan:         1,

			expected: []modification{},
		},
		{
			desc: "no modifications needed #2",

			currentRowIndex: 10,
			currentColIndex: 5,
			colSpan:         1,
			rowSpan:         1,

			expected: []modification{},
		},

		{
			desc: "colspan=2",

			currentRowIndex: 0,
			currentColIndex: 0,
			colSpan:         2,
			rowSpan:         1,

			expected: []modification{{y: 0, x: 1}},
		},
		{
			desc: "rowspan=2",

			currentRowIndex: 0,
			currentColIndex: 0,
			colSpan:         1,
			rowSpan:         2,

			expected: []modification{{y: 1, x: 0}},
		},
		{
			desc: "colspan=2 and rowspan=2",

			currentRowIndex: 0,
			currentColIndex: 0,
			colSpan:         2,
			rowSpan:         2,

			expected: []modification{
				/* the actual cell  */ {y: 0, x: 1},
				{y: 1, x: 0}, {y: 1, x: 1},
			},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			actual := calculateModifications(tC.currentRowIndex, tC.currentColIndex, tC.rowSpan, tC.colSpan, nil)
			if len(actual) != len(tC.expected) {
				t.Errorf("expected length %d but got %d", len(tC.expected), len(actual))
			}

			if !reflect.DeepEqual(actual, tC.expected) {
				t.Errorf("expected %+v but got %+v", tC.expected, actual)
			}
		})
	}
}

func TestApplyModifications(t *testing.T) {
	testCases := []struct {
		desc string

		contents      [][][]byte
		modifications []modification

		expected [][][]byte
	}{
		{
			desc: "add in same row",

			contents: [][][]byte{
				{
					[]byte("A"),
				},
			},
			modifications: []modification{
				{
					y:    0,
					x:    0,
					data: []byte("the modification"),
				},
			},

			expected: [][][]byte{
				{
					[]byte("the modification"),
					[]byte("A"),
				},
			},
		},
		{
			desc: "add in row below",

			contents: [][][]byte{
				{
					[]byte("A"),
				},
				{
					[]byte("B"),
				},
			},
			modifications: []modification{
				{
					y:    1,
					x:    0,
					data: []byte("the modification"),
				},
			},

			expected: [][][]byte{
				{
					[]byte("A"),
				},
				{
					[]byte("the modification"),
					[]byte("B"),
				},
			},
		},

		{
			desc: "grow two rows below",

			contents: [][][]byte{
				{
					[]byte("A"),
					[]byte("B"),
				},
			},
			modifications: []modification{
				{
					y:    1,
					x:    0,
					data: []byte("A #2"),
				},
				{
					y:    2,
					x:    0,
					data: []byte("A #3"),
				},
			},

			expected: [][][]byte{
				{
					[]byte("A"),
					[]byte("B"),
				},
				{
					[]byte("A #2"),
				},
				{
					[]byte("A #3"),
				},
			},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			output := applyModifications(tC.contents, tC.modifications)

			if !reflect.DeepEqual(output, tC.expected) {
				t.Errorf("expected %+v but got %+v", tC.expected, output)
			}
		})
	}
}

func TestCellWidth(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		expected int
	}{
		{desc: "empty", input: "", expected: 0},
		{desc: "ascii", input: "abc", expected: 3},
		{desc: "ascii with markdown", input: `**a** \| [b](/c)`, expected: 16},
		{desc: "latin with umlauts", input: "M\u00fcller", expected: 6},
		{desc: "cjk", input: "\u540d\u7a31", expected: 4},
		{desc: "cjk mixed with ascii", input: "ab\u540dc", expected: 5},
		{desc: "fullwidth latin", input: "\uff21\uff22", expected: 4},
		{desc: "emoji", input: "\U0001F60A", expected: 2},
		{desc: "zwj family emoji", input: "\U0001F468\u200d\U0001F469\u200d\U0001F467", expected: 2},
		{desc: "flag", input: "\U0001F1E9\U0001F1EA", expected: 2},
		{desc: "combining accent", input: "e\u0301", expected: 1},
		{desc: "zero width space", input: "a\u200bb", expected: 2},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			output := cellWidth([]byte(tC.input))
			if output != tC.expected {
				t.Errorf("expected %d but got %d for %q", tC.expected, output, tC.input)
			}
		})
	}
}

func TestCalculateMaxCounts_DisplayWidth(t *testing.T) {
	input := [][][]byte{
		{
			[]byte("Name"),
			[]byte("City"),
		},
		{
			[]byte("\u738b\u5c0f\u660e"), // 3 CJK characters = 6 columns
			[]byte("\u6771\u4eac"),       // 2 CJK characters = 4 columns
		},
		{
			[]byte("Jos\u00e9"),
			[]byte("e\u0301"),
		},
	}

	output := calculateMaxCounts(input)
	expected := []int{6, 4}

	if !reflect.DeepEqual(output, expected) {
		t.Errorf("expected %+v but got %v", expected, output)
	}
}

func BenchmarkCellWidth(b *testing.B) {
	ascii := []byte("Lorem ipsum dolor sit amet, consectetur adipiscing elit 42")
	unicode := []byte("Lorem ipsum \u540d\u7a31 dolor sit amet \U0001F60A")

	b.Run("ascii", func(b *testing.B) {
		for b.Loop() {
			cellWidth(ascii)
		}
	})
	b.Run("unicode", func(b *testing.B) {
		for b.Loop() {
			cellWidth(unicode)
		}
	})
}
