package converter

import (
	"errors"

	"golang.org/x/net/html"
)

// ErrTooLarge is returned if the document or the output is too large.
var ErrTooLarge = errors.New("the document or the output is too large")

// Even one of the largest pages (the html spec with 16 MB of html) stays below this limit.
const defaultMaxBytes = 20_000_000 // 20 MB

// documentSize returns the length of all the texts, tag names and attributes.
func documentSize(node *html.Node) int64 {
	size := int64(len(node.Data))
	for _, attr := range node.Attr {
		size += int64(len(attr.Key) + len(attr.Val))
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		size += documentSize(child)
	}
	return size
}
