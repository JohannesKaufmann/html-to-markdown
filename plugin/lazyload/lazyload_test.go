package lazyload_test

import (
	"bytes"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/lazyload"
)

func TestNewLazyloadPlugin(t *testing.T) {
	runs := []struct {
		desc     string
		plugin   converter.Plugin
		input    string
		expected string
	}{
		{
			desc:     "first attribute wins",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img data-original="/b.jpg" data-src="/a.jpg">`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "skip empty attribute and placeholder",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img data-src=" " data-original="data:image/gif;base64,abc" data-lazy-src=" /a.jpg ">`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "placeholder does not override the src",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img src="/a.jpg" data-src="data:image/gif;base64,abc">`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "template does not override the src",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img src="/cat_300.jpg" data-src="/cat_{width}.jpg">`,
			expected: `![](/cat_300.jpg)`,
		},
		{
			desc:     "json does not override the src",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img src="/a.jpg" data-src='{"default":"/b.jpg"}'>`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "skip template and use the next attribute",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img data-src="{{ image.url }}" data-original="/a.jpg">`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "template in the srcset",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img srcset="/a.jpg 300w" data-srcset="/a_{width}.jpg 800w">`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "image from the noscript",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img><noscript><img src="/a.jpg"></noscript>`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "srcset before the image from the noscript",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img data-srcset="/a.jpg 800w"><noscript><img src="/b.jpg"></noscript>`,
			expected: `![](/a.jpg)`,
		},

		{
			desc:     "unknown attribute",
			plugin:   lazyload.NewLazyloadPlugin(),
			input:    `<img src="/blank.gif" data-image-url="/a.jpg">`,
			expected: `![](/blank.gif)`,
		},
		{
			desc:     "custom attribute",
			plugin:   lazyload.NewLazyloadPlugin(lazyload.WithImageSrcAttributes("data-image-url")),
			input:    `<img src="/blank.gif" data-image-url="/a.jpg">`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "custom attribute before the default attributes",
			plugin:   lazyload.NewLazyloadPlugin(lazyload.WithImageSrcAttributes("data-large", "data-image-url")),
			input:    `<img data-src="/b.jpg" data-image-url="/a.jpg">`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "default attributes still work",
			plugin:   lazyload.NewLazyloadPlugin(lazyload.WithImageSrcAttributes("data-image-url")),
			input:    `<img data-src="/a.jpg">`,
			expected: `![](/a.jpg)`,
		},
		{
			desc:     "uppercase custom attribute",
			plugin:   lazyload.NewLazyloadPlugin(lazyload.WithImageSrcAttributes("data-imageUrl")),
			input:    `<img data-imageUrl="/a.jpg">`,
			expected: `![](/a.jpg)`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			// The order of the plugins should not matter
			for _, plugins := range [][]converter.Plugin{
				{base.NewBasePlugin(), commonmark.NewCommonmarkPlugin(), run.plugin},
				{run.plugin, base.NewBasePlugin(), commonmark.NewCommonmarkPlugin()},
			} {
				conv := converter.NewConverter(converter.WithPlugins(plugins...))

				out, err := conv.ConvertString(run.input)
				if err != nil {
					t.Fatal(err)
				}
				if out != run.expected {
					t.Errorf("expected %q but got %q", run.expected, out)
				}
			}
		})
	}
}

func TestGoldenFiles(t *testing.T) {
	goldenFileConvert := func(htmlInput []byte) ([]byte, error) {
		conv := converter.NewConverter(
			converter.WithPlugins(
				base.NewBasePlugin(),
				commonmark.NewCommonmarkPlugin(),
				lazyload.NewLazyloadPlugin(),
			),
		)

		return conv.ConvertReader(bytes.NewReader(htmlInput))
	}

	tester.GoldenFiles(t, goldenFileConvert, goldenFileConvert)
}
