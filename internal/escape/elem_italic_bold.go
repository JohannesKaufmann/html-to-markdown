package escape

import (
	"unicode"
)

func IsItalicOrBold(chars []byte, index int) int {
	if chars[index] != '*' && chars[index] != '_' {
		return -1
	}

	if IsAfterDelimiter(chars, index) {
		return 1
	}

	next := getNextAsRune(chars, index)

	nextIsWhitespace := unicode.IsSpace(next) || next == 0
	if nextIsWhitespace {
		// "not followed by Unicode whitespace"
		return -1
	}

	if chars[index] == '_' && isLetterOrDigitRune(next) && isLetterOrDigitRune(getPrevAsRune(chars, index)) {
		// Inside a word (e.g. "snake_case") an underscore is never recognized
		// as a delimiter. That is different for an asterisk (e.g. "snake*case*").
		return -1
	}

	return 1
}

func isLetterOrDigitRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
