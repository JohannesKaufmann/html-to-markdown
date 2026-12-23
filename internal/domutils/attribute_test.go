package domutils

import (
	"testing"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"golang.org/x/net/html"
)

func TestSetAttribute(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:  "add attribute",
			input: `<img alt="Cat">`,
			expected: `
├─body
│ ├─img (alt="Cat" src="/new.jpg")
			`,
		},
		{
			desc:  "change attribute",
			input: `<img src="/old.jpg" alt="Cat">`,
			expected: `
├─body
│ ├─img (src="/new.jpg" alt="Cat")
			`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			image := dom.FindFirstNode(doc, func(node *html.Node) bool {
				return dom.NodeName(node) == "img"
			})
			SetAttribute(image, "src", "/new.jpg")

			tester.ExpectRepresentation(t, doc, "output", run.expected)
		})
	}
}
