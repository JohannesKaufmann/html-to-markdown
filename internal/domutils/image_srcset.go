package domutils

import (
	"cmp"
	"context"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"golang.org/x/net/html"
)

func isImageWithoutURL(node *html.Node) bool {
	return isEmptyImage(node) ||
		dom.NodeName(node) == "img" && textutils.IsDataURI(dom.GetAttributeOr(node, "src", ""))
}

// getSrcsetURL returns the largest image from the srcset of an img or source.
// It is empty if there is just an inline image (often a placeholder).
func getSrcsetURL(node *html.Node) string {
	url := textutils.LargestSrcsetURL(dom.GetAttributeOr(node, "srcset", ""))
	if textutils.IsDataURI(url) {
		return ""
	}
	return url
}

// isForSmallScreens checks for a media like "(max-width: 600px)"
func isForSmallScreens(source *html.Node) bool {
	media := dom.GetAttributeOr(source, "media", "")
	return strings.Contains(strings.ToLower(media), "max-width")
}

func nameIsPicture(node *html.Node) bool {
	return dom.NodeName(node) == "picture"
}

// collectPictureURLs returns the url for every image that is directly inside a picture.
//
// That is the image from the first source that is not just for small screens.
// Only if there is no such source, the first one is used.
//
// The sources can be different images (e.g. another crop for phones),
// so the sizes are only compared inside of one source.
func collectPictureURLs(doc *html.Node) map[*html.Node]string {
	urls := make(map[*html.Node]string)

	for _, picture := range dom.FindAllNodes(doc, nameIsPicture) {
		largeScreenURL, smallScreenURL := "", ""

		for node := picture.FirstChild; node != nil; node = node.NextSibling {
			switch dom.NodeName(node) {
			case "source":
				if isForSmallScreens(node) {
					smallScreenURL = cmp.Or(smallScreenURL, getSrcsetURL(node))
				} else {
					largeScreenURL = cmp.Or(largeScreenURL, getSrcsetURL(node))
				}
			case "img":
				// The browser also ignores the sources after the image
				urls[node] = cmp.Or(largeScreenURL, smallScreenURL)
			}
		}
	}

	return urls
}

// UseImageSrcset sets the src if it is empty or just contains an inline image (often a placeholder).
// It uses the largest image from the srcset or otherwise from the sources of the picture.
//
// The browser would also display one of these images. But it chooses based
// on the screen size, which we don't know. So we assume a large screen.
func UseImageSrcset(ctx context.Context, doc *html.Node) {
	pictureURLs := collectPictureURLs(doc)

	for _, image := range dom.FindAllNodes(doc, isImageWithoutURL) {
		url := getSrcsetURL(image)
		if url == "" {
			url = pictureURLs[image]
		}

		if url != "" {
			SetAttribute(image, "src", url)
		}
	}
}
