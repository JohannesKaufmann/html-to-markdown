package textutils

import "strings"

// IsDataURI checks for an inline file (e.g. "data:image/gif;base64,...").
func IsDataURI(url string) bool {
	const prefix = "data:"

	url = strings.TrimSpace(url)
	return len(url) >= len(prefix) && strings.EqualFold(url[:len(prefix)], prefix)
}
