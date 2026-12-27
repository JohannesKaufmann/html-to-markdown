package domutils

import (
	"context"
	"testing"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"golang.org/x/net/html"
)

func TestRemoveEmptyElements(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:  "remove and merge the text",
			input: `one<i></i>two<i class="icon"></i>three`,
			expected: `
├─body
│ ├─#text "onetwothree"
			`,
		},
		{
			desc:  "only contains empty elements",
			input: `<p><i><b><i></i></b><b></b></i></p>`,
			expected: `
├─body
│ ├─p
			`,
		},
		{
			desc:  "keep the element around it",
			input: `<b>one<i></i></b>`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "one"
			`,
		},
		{
			desc:  "keep whitespace and other elements",
			input: `<i> </i><i><img src="/a.png"></i><u></u>`,
			expected: `
├─body
│ ├─i
│ │ ├─#text " "
│ ├─i
│ │ ├─img (src="/a.png")
│ ├─u
			`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			RemoveEmptyElements(context.Background(), doc, func(node *html.Node) bool {
				name := dom.NodeName(node)
				return name == "b" || name == "i"
			})

			tester.ExpectRepresentation(t, doc, "output", run.expected)
		})
	}
}
