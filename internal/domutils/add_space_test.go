package domutils

import (
	"context"
	"testing"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"golang.org/x/net/html"
)

func TestAddSpace(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:  "space needed before & after",
			input: `before<strong><code>inline code</code></strong>after`,
			expected: `
├─body
│ ├─#text "before "
│ ├─strong
│ │ ├─code
│ │ │ ├─#text "inline code"
│ ├─#text " after"
			`,
		},
		{
			desc:  "no surrounding text",
			input: `<strong><code>inline code</code></strong>`,
			expected: `
├─body
│ ├─strong
│ │ ├─code
│ │ │ ├─#text "inline code"
			`,
		},
		{
			desc:  "no space needed next to punctuation",
			input: `(<strong><code>inline code</code></strong>).`,
			expected: `
├─body
│ ├─#text "("
│ ├─strong
│ │ ├─code
│ │ │ ├─#text "inline code"
│ ├─#text ")."
			`,
		},
		{
			desc:  "only on the side of the code",
			input: `before<strong>run <em><code>inline code</code></em></strong><span>after</span>`,
			expected: `
├─body
│ ├─#text "before"
│ ├─strong
│ │ ├─#text "run "
│ │ ├─em
│ │ │ ├─code
│ │ │ │ ├─#text "inline code"
│ ├─#text " "
│ ├─span
│ │ ├─#text "after"
			`,
		},
		{
			desc:  "don't change the content of a code block",
			input: `<pre>before<strong><code>inline code</code></strong>after</pre>`,
			expected: `
├─body
│ ├─pre
│ │ ├─#text "before"
│ │ ├─strong
│ │ │ ├─code
│ │ │ │ ├─#text "inline code"
│ │ ├─#text "after"
			`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			AddSpace(context.Background(), doc, func(n *html.Node) bool {
				name := dom.NodeName(n)
				if name == "strong" || name == "b" {
					return true
				}
				if name == "em" || name == "i" {
					return true
				}
				return false
			}, func(n *html.Node) bool {
				return dom.NodeName(n) == "code"
			})

			tester.ExpectRepresentation(t, doc, "output", run.expected)
		})
	}
}
