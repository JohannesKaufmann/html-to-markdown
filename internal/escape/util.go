package escape

import "unicode/utf8"

// TODO: move to markers package?

func IsSpace(b byte) bool {
	switch b {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x85, 0xA0:
		return true
	}
	return false
}

func IsDigit(b byte) bool {
	switch b {
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return true
	}
	return false
}

// isLetterOrDigit only checks for ASCII characters.
func isLetterOrDigit(b byte) bool {
	return IsDigit(b) || ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z')
}

func getPrev(chars []byte, index int) byte {
	for i := index - 1; i >= 0; i-- {
		if chars[i] == placeholderByte {
			continue
		}
		return chars[i]
	}
	return 0
}

func getNext(chars []byte, index int) byte {
	for i := index + 1; i < len(chars); i++ {
		if chars[i] == placeholderByte {
			continue
		}
		return chars[i]
	}
	return 0
}

func getPrevAsRune(chars []byte, index int) rune {
	for i := index - 1; i >= 0; i-- {
		if chars[i] == placeholderByte {
			continue
		}

		r, _ := utf8.DecodeLastRune(chars[:i+1])

		return r
	}
	return 0
}
func getNextAsRune(source []byte, index int) rune {
	for i := index + 1; i < len(source); i++ {
		if source[i] == placeholderByte {
			continue
		}

		r, _ := utf8.DecodeRune(source[i:])
		return r
	}
	return 0
}

// TODO: make public?
func GetNextAsRune(source []byte, index int) rune {
	return getNextAsRune(source, index)
}

// IsAfterDelimiter checks if the character directly follows the same character, where
// the previous one is not from the text but part of the markdown syntax.
//
// For example in "*italic**" the last asterisk needs to be escaped, since
// it would otherwise be recognized as part of the delimiter.
func IsAfterDelimiter(chars []byte, index int) bool {
	// The characters from the text have a placeholder in front of them
	if index < 2 || chars[index-1] != placeholderByte || chars[index-2] != chars[index] {
		return false
	}
	return index < 3 || chars[index-3] != placeholderByte
}
