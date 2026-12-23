package escape

// IsAfterFootnoteReference checks for the characters that would
// change the meaning of a footnote reference in front of it:
//   - "[^1](/page)" would be a link
//   - "[^1]: text" would be a footnote definition (but only at the start of a line)
func IsAfterFootnoteReference(chars []byte, index int) int {
	if chars[index] != '(' && chars[index] != ':' {
		return -1
	}

	i := index - 1
	if i >= 0 && chars[i] == placeholderByte {
		i--
	}

	// Go backwards through the reference
	if i < 0 || chars[i] != ']' {
		return -1
	}
	i--

	end := i
	for i >= 0 && IsDigit(chars[i]) {
		i--
	}
	if i == end || i < 1 || chars[i] != '^' || chars[i-1] != '[' {
		return -1
	}
	i -= 2

	if i >= 0 && (chars[i] == placeholderByte || chars[i] == '\\') {
		// It is just text that looks like a reference
		return -1
	}

	if chars[index] == '(' {
		return 1
	}

	for ; i >= 0 && chars[i] != '\n'; i-- {
		if chars[i] != ' ' {
			return -1
		}
	}
	return 1
}
