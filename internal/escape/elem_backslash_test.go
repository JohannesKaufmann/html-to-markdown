package escape

import (
	"testing"
)

func TestIsBackslash(t *testing.T) {
	runs := []struct {
		name  string
		chars string

		expected int
	}{
		{"before a lowercase letter", `\a`, -1},
		{"before an uppercase letter", `\Z`, -1},
		{"before a digit", `\0`, -1},

		{"before punctuation", `\_`, 1},
		{"before another backslash", `\\`, 1},
		{"before a placeholder and punctuation", "\\\a*", 1},
		{"before a space", `\ `, 1},
		{"before a newline", "\\\n", 1},
		{"before a non-ascii letter", `\é`, 1},
		{"at the end", `\`, 1},

		{"not a backslash", `a\`, -1},
	}
	for _, run := range runs {
		t.Run(run.name, func(t *testing.T) {
			actual := IsBackslash([]byte(run.chars), 0)
			if actual != run.expected {
				t.Errorf("expected %d but got %d", run.expected, actual)
			}
		})
	}
}
