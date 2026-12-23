package textutils

import (
	"bytes"

	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/escape"
)

const (
	DOUBLE_QUOTE = '"'
	SINGLE_QUOTE = '\''
)

func SurroundBy(content []byte, chars []byte) []byte {
	content = append(chars, content...)
	content = append(content, chars...)
	return content
}

// SurroundByQuotes returns the content as a quoted link or image title.
func SurroundByQuotes(content []byte) []byte {
	if len(content) == 0 {
		return nil
	}

	// Needs to happen before the quotes are escaped,
	// since that adds backslashes that should stay as they are.
	content = escape.EscapeBackslashes([]byte(escape.EscapeHTML(string(content))))

	containsDoubleQuote := bytes.ContainsRune(content, DOUBLE_QUOTE)
	containsSingleQuote := bytes.ContainsRune(content, SINGLE_QUOTE)

	if containsDoubleQuote && containsSingleQuote {
		// Escape all quotes
		content = bytes.ReplaceAll(content, []byte(`"`), []byte(`\"`))

		// Surround the content by double quotes
		return SurroundBy(content, []byte(`"`))
	}
	if containsDoubleQuote {
		// Since it contains double quotes (but no single quotes)
		// we can surround it by single quotes
		return SurroundBy(content, []byte(`'`))
	}

	// It may contain single quotes, but definitely no double quotes,
	// so we can safely surround it by double quotes.
	return SurroundBy(content, []byte(`"`))
}
