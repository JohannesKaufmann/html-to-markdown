package escape

import (
	"strings"
	"testing"
)

func TestIsAfterFootnoteReference(t *testing.T) {
	runs := []struct {
		desc string
		// For readability "¶" is used for the placeholder.
		// The last character is the one that is checked.
		input    string
		expected int
	}{
		{"link", "Naples[^1]¶(", 1},
		{"link with longer label", "Naples[^12]¶(", 1},
		{"link at the start", "[^1]¶(", 1},
		{"definition at the start", "[^1]¶:", 1},
		{"definition after newline", "Pizza\n[^1]¶:", 1},
		{"definition after newline and spaces", "Pizza\n  [^1]¶:", 1},

		{"colon in the middle of the line", "Naples[^1]¶:", -1},
		{"space in between", "[^1] ¶(", -1},
		{"not a reference", "Naples¶(", -1},
		{"normal link reference", "[1]¶(", -1},
		{"no label", "[^]¶(", -1},
		{"no opening bracket", "^1]¶(", -1},
		{"text that looks like a reference", "¶[^1¶]¶(", -1},
		{"text that was already escaped", `\[^1]¶(`, -1},
		{"only the character", "(", -1},
		{"only the bracket", "](", -1},
		{"other character", "[^1]a", -1},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			chars := []byte(strings.ReplaceAll(run.input, "¶", string(placeholderByte)))

			output := IsAfterFootnoteReference(chars, len(chars)-1)
			if output != run.expected {
				t.Errorf("expected %d but got %d", run.expected, output)
			}
		})
	}
}
