package textutils

import (
	"bytes"

	"github.com/JohannesKaufmann/html-to-markdown/v2/marker"
)

// DelimiterForEveryLine puts the delimiter not just at the start and end of the string
// but if the text is divided on multiple lines, puts the delimiters on every line with content.
// A hard line break stays within the same span: splitting there can put an
// emphasis delimiter inside a Markdown link label.
func DelimiterForEveryLine(text []byte, delimiter []byte) []byte {
	var buf bytes.Buffer

	// Always escape the character of the delimiter. Normally "* a" does not need it,
	// but as "*** a**" it would be recognized as part of the delimiter.
	char := string(delimiter[:1])
	text = bytes.ReplaceAll(text, []byte(string(marker.MarkerEscaping)+char), []byte(`\`+char))

	lines := bytes.Split(text, []byte("\n"))
	start, end := 0, 0
	for i, line := range lines {
		end += len(line)
		// Hard breaks are inline syntax, including the backslash-only lines
		// produced by EscapeMultiLine for empty lines inside a link label.
		if i < len(lines)-1 && hasHardBreak(line) && len(bytes.TrimSpace(lines[i+1])) != 0 {
			end++
			continue
		}
		leftExtra, trimmed, rightExtra := SurroundingSpaces(text[start:end])

		if trimmed == nil {
			// For empty lines, we don't need a delimiter
			buf.Write(leftExtra)
			buf.Write(rightExtra)
		} else {
			buf.Write(leftExtra)
			buf.Write(delimiter)
			buf.Write(trimmed)
			buf.Write(delimiter)
			buf.Write(rightExtra)
		}

		// To join the lines again, add a newlines character
		if i < len(lines)-1 {
			buf.WriteRune('\n')
			end++
		}
		start = end
	}

	return buf.Bytes()
}

// hasHardBreak reports a Markdown hard break (two spaces or a single,
// unescaped backslash at the end of the line).
func hasHardBreak(line []byte) bool {
	if len(bytes.TrimSpace(line)) == 0 {
		return false
	}
	if bytes.HasSuffix(line, []byte("  ")) {
		return true
	}
	n := 0
	for i := len(line) - 1; i >= 0 && line[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}
