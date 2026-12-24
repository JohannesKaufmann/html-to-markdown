package textutils

import "strings"

// IsDataURI checks for an inline file (e.g. "data:image/gif;base64,...").
func IsDataURI(url string) bool {
	url = strings.ToLower(strings.TrimSpace(url))
	return strings.HasPrefix(url, "data:")
}
