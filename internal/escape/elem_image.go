package escape

func IsImageOrLink(chars []byte, index int) int {
	if chars[index] == '!' {
		nextIndex := index + 1
		if nextIndex < len(chars) && chars[nextIndex] == '[' {
			// It could be the start of an image
			return 1
		}
		return -1
	}

	if chars[index] == '[' {
		// It could be the start of a link. We don't look for the closing bracket,
		// since that could be anywhere: a link can go over multiple lines.
		return 1
	}

	return -1
}
