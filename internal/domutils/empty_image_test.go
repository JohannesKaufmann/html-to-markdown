package domutils

import (
	"context"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
)

func TestRemoveEmptyImages(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:  "keep image with src",
			input: `before<img src="/a.png">after`,
			expected: `
├─body
│ ├─#text "before"
│ ├─img (src="/a.png")
│ ├─#text "after"
			`,
		},
		{
			desc:  "remove images and merge the text",
			input: `one<img>two<img src=" ">three<img data-src="/lazy.png">`,
			expected: `
├─body
│ ├─#text "onetwothree"
			`,
		},
		{
			desc:  "nested and next to each other",
			input: `<p><b>one<img><img></b><a href="/"><img></a></p>`,
			expected: `
├─body
│ ├─p
│ │ ├─b
│ │ │ ├─#text "one"
│ │ ├─a (href="/")
			`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			RemoveEmptyImages(context.Background(), doc)

			tester.ExpectRepresentation(t, doc, "output", run.expected)
		})
	}
}
