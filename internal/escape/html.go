package escape

import (
	"regexp"
	"strings"
)

var characterEntity = regexp.MustCompile(`&(#[0-9]+|#[xX][0-9a-fA-F]+|[a-zA-Z][a-zA-Z0-9]*);`)

// EscapeHTML makes sure that the text is not recognized as html.
//
// It uses "&lt;" and not "\<", since that is also safe in places
// where the content is not parsed as markdown.
//
// The ">" is only a problem at the start of a line, see IsBlockQuote.
func EscapeHTML(content string) string {
	// The text "&lt;" would otherwise be displayed as "<". But in most
	// cases the "&" is completely fine and should stay readable.
	// https://github.com/JohannesKaufmann/html-to-markdown/issues/178
	content = characterEntity.ReplaceAllString(content, "&amp;$1;")

	var buf strings.Builder
	for i := range len(content) {
		if content[i] == '<' && !isHarmlessAngleBracket(content, i) {
			buf.WriteString("&lt;")
			continue
		}
		buf.WriteByte(content[i])
	}
	return buf.String()
}

// There can't be a space at the start of a tag or autolink, so "a < b" and "a <= b"
// are harmless. But "<=a@example.com>" would be recognized as an email address.
//
// If the text ends here we don't know what comes next, so it needs to be escaped.
func isHarmlessAngleBracket(content string, index int) bool {
	rest := strings.TrimPrefix(content[index+1:], "=")
	return strings.HasPrefix(rest, " ") || strings.HasPrefix(rest, "\n")
}
