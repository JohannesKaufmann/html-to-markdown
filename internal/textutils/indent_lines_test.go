package textutils

import (
	"strings"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/marker"
)

func TestIndentFollowingLines(t *testing.T) {
	// For readability "¶" is used for the newline inside of code blocks
	codeNewline := string(marker.MarkerCodeBlockNewline)

	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:     "empty",
			input:    "",
			expected: "",
		},
		{
			desc:     "one line",
			input:    "line 1",
			expected: "line 1",
		},
		{
			desc:     "two lines",
			input:    "line 1\nline 2",
			expected: "line 1\n    line 2",
		},
		{
			desc:     "keep the existing indent",
			input:    "- a\n  - b",
			expected: "- a\n      - b",
		},
		{
			desc:     "empty lines",
			input:    "line 1\n\nline 2\n",
			expected: "line 1\n    \n    line 2\n    ",
		},
		{
			desc:     "line with only spaces",
			input:    "- a\n  \n  b",
			expected: "- a\n      \n      b",
		},
		{
			desc:     "code block with a non-breaking space",
			input:    "```\na¶\u00a0¶b\n```",
			expected: "```\n    a¶    \u00a0¶    b\n    ```",
		},
		{
			desc:     "code block",
			input:    "```\na¶¶  b\n```",
			expected: "```\n    a¶    ¶      b\n    ```",
		},
		{
			desc:     "code block starting with a blank line",
			input:    "```\n¶a\n```",
			expected: "```\n    ¶    a\n    ```",
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			input := strings.ReplaceAll(run.input, "¶", codeNewline)

			output := string(IndentFollowingLines([]byte(input), []byte("    ")))
			output = strings.ReplaceAll(output, codeNewline, "¶")

			if output != run.expected {
				t.Errorf("expected %q but got %q", run.expected, output)
			}
		})
	}
}
