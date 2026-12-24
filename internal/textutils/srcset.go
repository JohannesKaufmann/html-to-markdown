package textutils

import (
	"strconv"
	"strings"
)

// The whitespace characters as defined by the html spec
const htmlWhitespace = " \t\n\f\r"

// parseSrcsetDescriptor returns the number of a width (e.g. "800w") or density (e.g. "2x").
func parseSrcsetDescriptor(descriptor string) (size float64, ok bool) {
	fields := strings.Fields(descriptor)
	if len(fields) == 0 {
		// Without a descriptor it is the same as "1x"
		return 1, true
	}

	// The width can be followed by a height (e.g. "800w 600h")
	first := fields[0]

	number := strings.TrimRight(first, "wx")
	if len(first)-len(number) != 1 {
		return 0, false
	}

	size, err := strconv.ParseFloat(number, 64)
	return size, err == nil && size >= 0
}

// LargestSrcsetURL returns the url with the largest width or density
// from a srcset (e.g. "/small.jpg 320w, /large.jpg 800w").
// It is empty if there is no valid url.
//
// Just splitting by comma is not possible, since the urls can also contain commas.
// So this follows the steps of the html spec:
// https://html.spec.whatwg.org/multipage/images.html#parsing-a-srcset-attribute
func LargestSrcsetURL(srcset string) string {
	largestURL := ""
	largestSize := -1.0

	for {
		srcset = strings.TrimLeft(srcset, htmlWhitespace+",")
		if srcset == "" {
			return largestURL
		}

		// The url goes until the next whitespace...
		url, descriptor := srcset, ""
		if i := strings.IndexAny(srcset, htmlWhitespace); i != -1 {
			url = srcset[:i]
		}
		srcset = srcset[len(url):]

		// ...and the descriptor until the next comma.
		// But a comma at the end of the url means that there is no descriptor.
		if trimmed := strings.TrimRight(url, ","); trimmed != url {
			url = trimmed
		} else {
			descriptor, srcset, _ = strings.Cut(srcset, ",")
		}

		size, ok := parseSrcsetDescriptor(descriptor)
		if ok && size > largestSize {
			largestURL, largestSize = url, size
		}
	}
}
