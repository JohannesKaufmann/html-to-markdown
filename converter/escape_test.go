package converter

import (
	"bytes"
	"testing"
)

func TestEscapeContent(t *testing.T) {
	conv := NewConverter()
	conv.Register.EscapedChar('>')

	input := []byte{'a', '>'}

	output := conv.escapeContent(input)
	if len(output) != 3 {
		t.Error("expected different length")
	}
	// Since '>' is a character used for quotes in markdown,
	// there should be a marker before it.
	if output[0] != 'a' || output[1] != placeholderByte || output[2] != '>' {
		t.Error("expected different characters")
	}
}

func TestUnEscapeContent(t *testing.T) {
	conv := NewConverter()
	conv.Register.UnEscaper(func(chars []byte, index int) int {
		if chars[index] != '>' {
			return -1
		}

		// A bit too simplistic for demonstration purposes.
		// Normally here would be content to check if the escaping is necessary...
		return 1
	}, PriorityStandard)

	input := []byte{placeholderByte, 'a', 'b'}
	output := conv.unEscapeContent(input)
	if len(output) != 2 {
		t.Error("expected different length")
	}
	// No escaping needed
	if output[0] != 'a' || output[1] != 'b' {
		t.Error("expected different characters")
	}

	input = []byte{placeholderByte, '>', 'a'}
	output = conv.unEscapeContent(input)
	if len(output) != 3 {
		t.Error("expected different length")
	}
	// Escaping needed
	if output[0] != '\\' || output[1] != '>' || output[2] != 'a' {
		t.Error("expected different characters")
	}
}

func TestUnEscapeContent_MultipleHandlers(t *testing.T) {
	const m = "\a" // the placeholder

	conv := NewConverter()

	// Registered first, but it should run last
	conv.Register.UnEscaper(func(chars []byte, index int) int {
		if chars[index] == '*' || chars[index] == '#' {
			return 1
		}
		return -1
	}, PriorityLate)

	// Handles two stars at once, so that only the first one is escaped
	conv.Register.UnEscaper(func(chars []byte, index int) int {
		if bytes.HasPrefix(chars[index:], []byte("*"+m+"*")) {
			return 3
		}
		return -1
	}, PriorityEarly)

	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{"empty", "", ""},
		{"no placeholder", "a*b", "a*b"},
		{"no handler matches", "a" + m + "-b", "a-b"},
		{"second handler matches", m + "*a" + m + "#", `\*a\#`},
		{"first handler wins", m + "*" + m + "*a", `\**a`},
		{"both handlers", m + "*" + m + "*" + m + "*", `\**\*`},
		{"placeholder at the end", "a" + m, "a"},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			output := conv.unEscapeContent([]byte(run.input))
			if string(output) != run.expected {
				t.Errorf("expected %q but got %q", run.expected, output)
			}
		})
	}
}
