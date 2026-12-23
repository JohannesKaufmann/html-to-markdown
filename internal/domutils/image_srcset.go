package domutils

import (
	"context"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"golang.org/x/net/html"
)

func setAttribute(node *html.Node, key string, value string) {
	for i := range node.Attr {
		if node.Attr[i].Key == key {
			node.Attr[i].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}

func isDataURI(url string) bool {
	url = strings.ToLower(strings.TrimSpace(url))
	return strings.HasPrefix(url, "data:")
}

func isImageWithoutURL(node *html.Node) bool {
	return isEmptyImage(node) ||
		dom.NodeName(node) == "img" && isDataURI(dom.GetAttributeOr(node, "src", ""))
}

// getSrcsetURL returns the largest image from the srcset of an img or source.
// It is empty if there is just an inline image (often a placeholder).
func getSrcsetURL(node *html.Node) string {
	url := textutils.LargestSrcsetURL(dom.GetAttributeOr(node, "srcset", ""))
	if isDataURI(url) {
		return ""
	}
	return url
}

// isForSmallScreens checks for a media like "(max-width: 600px)"
func isForSmallScreens(source *html.Node) bool {
	media := dom.GetAttributeOr(source, "media", "")
	return strings.Contains(strings.ToLower(media), "max-width")
}

// getPictureURL returns the image from the first source that is not just for small screens.
// Only if there is no such source, the first one is used.
//
// The sources can be different images (e.g. another crop for phones),
// so the sizes are only compared inside of one source.
func getPictureURL(image *html.Node) string {
	if image.Parent == nil || dom.NodeName(image.Parent) != "picture" {
		return ""
	}

	smallScreenURL := ""
	// The browser also ignores the sources after the image
	for node := image.Parent.FirstChild; node != image; node = node.NextSibling {
		if dom.NodeName(node) != "source" {
			continue
		}

		url := getSrcsetURL(node)
		if url != "" && !isForSmallScreens(node) {
			return url
		}
		if smallScreenURL == "" {
			smallScreenURL = url
		}
	}
	return smallScreenURL
}

// UseImageSrcset sets the src if it is empty or just contains an inline image (often a placeholder).
// It uses the largest image from the srcset or otherwise from the sources of the picture.
//
// The browser would also display one of these images. But it chooses based
// on the screen size, which we don't know. So we assume a large screen.
func UseImageSrcset(ctx context.Context, doc *html.Node) {
	for _, image := range dom.FindAllNodes(doc, isImageWithoutURL) {
		url := getSrcsetURL(image)
		if url == "" {
			url = getPictureURL(image)
		}

		if url != "" {
			setAttribute(image, "src", url)
		}
	}
}
