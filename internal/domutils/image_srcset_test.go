package domutils

import (
	"context"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
)

func TestUseImageSrcset(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:  "no src",
			input: `<img srcset="/s.jpg 320w, /l.jpg 800w">`,
			expected: `
├─body
│ ├─img (srcset="/s.jpg 320w, /l.jpg 800w" src="/l.jpg")
			`,
		},
		{
			desc:  "empty src",
			input: `<img src=" " srcset="/s.jpg 1x, /l.jpg 2x">`,
			expected: `
├─body
│ ├─img (src="/l.jpg" srcset="/s.jpg 1x, /l.jpg 2x")
			`,
		},
		{
			desc:  "inline placeholder as src",
			input: `<img src="data:image/gif;base64,abc" srcset="/l.jpg 800w">`,
			expected: `
├─body
│ ├─img (src="/l.jpg" srcset="/l.jpg 800w")
			`,
		},
		{
			desc:  "keep normal src",
			input: `<img src="/a.jpg" srcset="/l.jpg 800w">`,
			expected: `
├─body
│ ├─img (src="/a.jpg" srcset="/l.jpg 800w")
			`,
		},
		{
			desc:  "keep inline image without srcset",
			input: `<img src="data:image/gif;base64,abc"><img src="data:image/gif;base64,abc" srcset="">`,
			expected: `
├─body
│ ├─img (src="data:image/gif;base64,abc")
│ ├─img (src="data:image/gif;base64,abc" srcset="")
			`,
		},
		{
			desc:  "placeholder in the srcset is not used",
			input: `<img srcset="data:image/gif;base64,abc 1w">`,
			expected: `
├─body
│ ├─img (srcset="data:image/gif;base64,abc 1w")
			`,
		},
		{
			desc:  "only for images",
			input: `<picture><source srcset="/l.jpg 800w"></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (srcset="/l.jpg 800w")
			`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			UseImageSrcset(context.Background(), doc)

			tester.ExpectRepresentation(t, doc, "output", run.expected)
		})
	}
}
