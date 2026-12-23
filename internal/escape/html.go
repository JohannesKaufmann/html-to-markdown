package escape

import (
	"strings"
)

// EscapeHTML makes sure that the text is not recognized as html.
//
// It uses "&lt;" and not "\<", since that is also safe in places
// where the content is not parsed as markdown.
//
// The ">" is only a problem at the start of a line, see IsBlockQuote.
func EscapeHTML(content string) string {
	if !strings.ContainsAny(content, "<&") {
		return content
	}

	var buf strings.Builder
	for i := range len(content) {
		switch {
		case content[i] == '<' && !isHarmlessAngleBracket(content, i):
			buf.WriteString("&lt;")
		case content[i] == '&' && isCharacterEntity(content, i):
			buf.WriteString("&amp;")
		default:
			buf.WriteByte(content[i])
		}
	}
	return buf.String()
}

// The text "&lt;" or "&#60;" would otherwise be displayed as "<". But in most
// cases the "&" is completely fine and should stay readable.
// https://github.com/JohannesKaufmann/html-to-markdown/issues/178
func isCharacterEntity(content string, index int) bool {
	name := strings.TrimPrefix(content[index+1:], "#")
	for i := range len(name) {
		if name[i] == ';' {
			return i > 0
		}
		if !isLetterOrDigit(name[i]) {
			return false
		}
	}
	return false
}

// There can't be a space at the start of a tag or autolink, so "a < b" and "a <= b"
// are harmless. But "<=a@example.com>" would be recognized as an email address.
//
// If the text ends here we don't know what comes next, so it needs to be escaped.
func isHarmlessAngleBracket(content string, index int) bool {
	rest := strings.TrimPrefix(content[index+1:], "=")
	return strings.HasPrefix(rest, " ") || strings.HasPrefix(rest, "\n")
}
