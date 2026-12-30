package table

import (
	"reflect"
	"testing"
)

func newTestRow(contents ...string) []*cell {
	var row []*cell
	for _, content := range contents {
		row = append(row, &cell{content: []byte(content), width: cellWidth([]byte(content))})
	}
	return row
}

func TestCalculateMaxCounts(t *testing.T) {
	a := [][]*cell{
		newTestRow("Company A", "Max Müller", "Berlin"),   //  9     | 10 <-- | 6 <--
		newTestRow("Company Example", "John Doe", "Bonn"), // 15 <-- |  8     | 4
		newTestRow("A"),
	}

	output := calculateMaxCounts(a)
	expected := []int{15, 10, 6}

	if !reflect.DeepEqual(output, expected) {
		t.Errorf("expected %+v but got %v", expected, output)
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
	input := [][]*cell{
		newTestRow("Name", "City"),
		newTestRow("\u738b\u5c0f\u660e", "\u6771\u4eac"), // 3 and 2 CJK characters = 6 and 4 columns
		newTestRow("Jos\u00e9", "e\u0301"),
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
