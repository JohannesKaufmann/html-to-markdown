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
			desc:  "largest of the first source",
			input: `<picture><source srcset="/s.webp 320w, /l.webp 800w"><source srcset="/l.jpg 1200w"><img></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (srcset="/s.webp 320w, /l.webp 800w")
│ │ ├─source (srcset="/l.jpg 1200w")
│ │ ├─img (src="/l.webp")
			`,
		},
		{
			desc:  "skip source for small screens",
			input: `<picture><source media="(max-width: 600px)" srcset="/mobile.jpg 640w"><source srcset="/desktop.jpg, /desktop@2x.jpg 2x"><img></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (media="(max-width: 600px)" srcset="/mobile.jpg 640w")
│ │ ├─source (srcset="/desktop.jpg, /desktop@2x.jpg 2x")
│ │ ├─img (src="/desktop@2x.jpg")
			`,
		},
		{
			desc:  "skip source for medium screens",
			input: `<picture><source media="(MIN-WIDTH: 600px) and (MAX-WIDTH: 900px)" srcset="/tablet.jpg"><source media="(min-width: 901px)" srcset="/desktop.jpg"><img></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (media="(MIN-WIDTH: 600px) and (MAX-WIDTH: 900px)" srcset="/tablet.jpg")
│ │ ├─source (media="(min-width: 901px)" srcset="/desktop.jpg")
│ │ ├─img (src="/desktop.jpg")
			`,
		},
		{
			desc:  "only sources for small screens",
			input: `<picture><source media="(max-width: 900px)" srcset="/tablet.jpg"><source media="(max-width: 600px)" srcset="/mobile.jpg"><img></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (media="(max-width: 900px)" srcset="/tablet.jpg")
│ │ ├─source (media="(max-width: 600px)" srcset="/mobile.jpg")
│ │ ├─img (src="/tablet.jpg")
			`,
		},
		{
			desc:  "size does not matter between the sources",
			input: `<picture><source srcset="/desktop.jpg"><source media="(max-width: 600px)" srcset="/mobile.jpg, /mobile@2x.jpg 2x"><img></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (srcset="/desktop.jpg")
│ │ ├─source (media="(max-width: 600px)" srcset="/mobile.jpg, /mobile@2x.jpg 2x")
│ │ ├─img (src="/desktop.jpg")
			`,
		},
		{
			desc:  "skip placeholder and empty source",
			input: `<picture><source srcset="data:image/gif;base64,abc"><source srcset=""><source srcset="/a.jpg"><img></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (srcset="data:image/gif;base64,abc")
│ │ ├─source (srcset="")
│ │ ├─source (srcset="/a.jpg")
│ │ ├─img (src="/a.jpg")
			`,
		},
		{
			desc:  "srcset of the image before the sources",
			input: `<picture><source srcset="/l.jpg 800w"><img srcset="/s.jpg 320w"></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (srcset="/l.jpg 800w")
│ │ ├─img (srcset="/s.jpg 320w" src="/s.jpg")
			`,
		},
		{
			desc:  "sources if the srcset is a placeholder",
			input: `<picture><source srcset="/l.jpg 800w"><img srcset="data:image/gif;base64,abc 1w"></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (srcset="/l.jpg 800w")
│ │ ├─img (srcset="data:image/gif;base64,abc 1w" src="/l.jpg")
			`,
		},
		{
			desc:  "keep normal src inside a picture",
			input: `<picture><source srcset="/l.jpg 800w"><img src="/a.jpg"></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (srcset="/l.jpg 800w")
│ │ ├─img (src="/a.jpg")
			`,
		},
		{
			desc:  "ignore source after the image",
			input: `<picture><img><source srcset="/l.jpg 800w"></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─img
│ │ ├─source (srcset="/l.jpg 800w")
			`,
		},
		{
			desc:  "ignore source outside of a picture",
			input: `<div><source srcset="/l.jpg 800w"><img></div>`,
			expected: `
├─body
│ ├─div
│ │ ├─source (srcset="/l.jpg 800w")
│ │ ├─img
			`,
		},
		{
			desc:  "multiple images inside a picture",
			input: `<picture><source media="(max-width: 600px)" srcset="/mobile.jpg"><img><source srcset="/desktop.jpg"><img><source srcset="/other.jpg"></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (media="(max-width: 600px)" srcset="/mobile.jpg")
│ │ ├─img (src="/mobile.jpg")
│ │ ├─source (srcset="/desktop.jpg")
│ │ ├─img (src="/desktop.jpg")
│ │ ├─source (srcset="/other.jpg")
			`,
		},
		{
			desc:  "multiple pictures",
			input: `<picture><source srcset="/a.jpg"><img></picture><picture><img></picture><picture><source srcset="/b.jpg"><img></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (srcset="/a.jpg")
│ │ ├─img (src="/a.jpg")
│ ├─picture
│ │ ├─img
│ ├─picture
│ │ ├─source (srcset="/b.jpg")
│ │ ├─img (src="/b.jpg")
			`,
		},
		{
			desc:  "other elements inside a picture",
			input: `<picture><!--comment--><source srcset="/a.jpg"><span>text</span><img></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─#comment
│ │ ├─source (srcset="/a.jpg")
│ │ ├─span
│ │ │ ├─#text "text"
│ │ ├─img (src="/a.jpg")
			`,
		},
		{
			desc:  "image is not directly inside the picture",
			input: `<picture><source srcset="/a.jpg"><span><img></span></picture>`,
			expected: `
├─body
│ ├─picture
│ │ ├─source (srcset="/a.jpg")
│ │ ├─span
│ │ │ ├─img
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
