package domutils

import (
	"context"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"golang.org/x/net/html"
)

func TestUseNoscriptImages(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:  "image without src",
			input: `<img width="700"><noscript><img src="/cat.jpg" alt="Cat"></noscript>`,
			expected: `
├─body
│ ├─img (src="/cat.jpg" alt="Cat")
│ ├─noscript
│ │ ├─#text "<img src=\"/cat.jpg\" alt=\"Cat\">"
			`,
		},
		{
			desc:  "image inside a wrapper",
			input: `<div><img></div><noscript><img src="/cat.jpg" alt="Cat"></noscript>`,
			expected: `
├─body
│ ├─div
│ │ ├─img (src="/cat.jpg" alt="Cat")
│ ├─noscript
│ │ ├─#text "<img src=\"/cat.jpg\" alt=\"Cat\">"
			`,
		},
		{
			desc:  "keep image with src",
			input: `<img src="/a.jpg"><noscript><img src="/cat.jpg" alt="Cat"></noscript>`,
			expected: `
├─body
│ ├─img (src="/a.jpg")
│ ├─noscript
│ │ ├─#text "<img src=\"/cat.jpg\" alt=\"Cat\">"
			`,
		},
		{
			desc:  "wrapper with other content",
			input: `<div>text<img></div><noscript><img src="/cat.jpg" alt="Cat"></noscript>`,
			expected: `
├─body
│ ├─div
│ │ ├─#text "text"
│ │ ├─img
│ ├─noscript
│ │ ├─#text "<img src=\"/cat.jpg\" alt=\"Cat\">"
			`,
		},
		{
			desc:  "another element between",
			input: `<img><script>track()</script><noscript><img src="/cat.jpg" alt="Cat"></noscript>`,
			expected: `
├─body
│ ├─img
│ ├─script
│ │ ├─#text "track()"
│ ├─noscript
│ │ ├─#text "<img src=\"/cat.jpg\" alt=\"Cat\">"
			`,
		},
		{
			desc:  "tracking pixel",
			input: `<img><noscript><img src="/track" width="1"></noscript>`,
			expected: `
├─body
│ ├─img
│ ├─noscript
│ │ ├─#text "<img src=\"/track\" width=\"1\">"
			`,
		},
		{
			desc:  "noscript with text",
			input: `<img><noscript>Enable JavaScript <img src="/a.jpg"></noscript>`,
			expected: `
├─body
│ ├─img
│ ├─noscript
│ │ ├─#text "Enable JavaScript <img src=\"/a.jpg\">"
			`,
		},
		{
			desc:  "noscript with multiple images",
			input: `<img><noscript><img src="/a.jpg"><img src="/b.jpg"></noscript>`,
			expected: `
├─body
│ ├─img
│ ├─noscript
│ │ ├─#text "<img src=\"/a.jpg\"><img src=\"/b.jpg\">"
			`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			UseNoscriptImages(context.Background(), doc)

			tester.ExpectRepresentation(t, doc, "output", run.expected)
		})
	}
}

func TestUseNoscriptImages_WithoutParent(t *testing.T) {
	// Should not panic
	UseNoscriptImages(context.Background(), &html.Node{Type: html.ElementNode, Data: "img"})
}

func TestIsTrackingPixel(t *testing.T) {
	runs := []struct {
		input    string
		expected bool
	}{
		{`<img src="/track" width="1" height="1">`, true},
		{`<img src="/track" width="0" height="0">`, true},
		{`<img src="/track" height="1">`, true},

		{`<img src="/cat.jpg">`, false},
		{`<img src="/cat.jpg" width="100" height="100">`, false},
		{`<img src="/cat.jpg" width="100%">`, false},
	}
	for _, run := range runs {
		t.Run(run.input, func(t *testing.T) {
			image := findSingleImage(tester.Parse(t, run.input, ""))

			if output := isTrackingPixel(image); output != run.expected {
				t.Errorf("expected %v but got %v", run.expected, output)
			}
		})
	}
}
