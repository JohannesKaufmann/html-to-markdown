package escape

import "bytes"

// IsBackslash checks if the backslash has to be escaped.
//
// Before a letter or digit a backslash is just a normal character (e.g. "C:\Windows").
// But before punctuation or a newline it would be recognized as an escape. We also don't
// know what follows after the end, so when in doubt it gets escaped.
func IsBackslash(chars []byte, index int) int {
	if chars[index] != '\\' {
		return -1
	}

	if isLetterOrDigit(getNext(chars, index)) {
		return -1
	}

	return 1
}

// EscapeBackslashes is for content that is not part of the normal text (e.g. a link title)
// and thus does not go through the placeholders & UnEscapers.
func EscapeBackslashes(content []byte) []byte {
	var buf bytes.Buffer
	for i := range content {
		if IsBackslash(content, i) != -1 {
			buf.WriteByte('\\')
		}
		buf.WriteByte(content[i])
	}

	return buf.Bytes()
}
