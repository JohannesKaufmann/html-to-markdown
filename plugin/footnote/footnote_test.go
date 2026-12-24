package footnote_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/footnote"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/table"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	xhtml "golang.org/x/net/html"
)

func newConverter() *converter.Converter {
	return converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			table.NewTablePlugin(),
			footnote.NewFootnotePlugin(),
		),
	)
}

func convert(htmlInput []byte) ([]byte, error) {
	return newConverter().ConvertReader(bytes.NewReader(htmlInput))
}

func TestGoldenFiles(t *testing.T) {
	tester.GoldenFiles(t, convert, convert)
}

const pizzaInput = `
<article>
<p>Pizza was invented in Naples<sup id="ref1"><a href="#note1">1</a></sup>.</p>
<ol><li id="note1">Around 1700. <a href="#ref1">↩</a></li></ol>
</article>
`

func TestWithCustomRenderer(t *testing.T) {
	testCases := []struct {
		desc     string
		tagName  string
		renderFn converter.HandleRenderFunc
		isInline bool
		expected string
	}{
		{
			desc:     "the reference has priority over a renderer for sup",
			tagName:  "sup",
			renderFn: base.RenderAsHTML,
			isInline: true,
			expected: "Pizza was invented in Naples[^1].\n\n[^1]: Around 1700.",
		},
		{
			desc:     "content that is kept as html is not changed",
			tagName:  "article",
			renderFn: base.RenderAsHTML,
			expected: `<article><p>Pizza was invented in Naples<sup id="ref1"><a href="#note1">1</a></sup>.</p><ol><li id="note1">Around 1700. <a href="#ref1">↩</a></li></ol></article>`,
		},
		{
			desc:     "inside of a html wrapper",
			tagName:  "article",
			renderFn: base.RenderAsHTMLWrapper,
			expected: "<article>\n\nPizza was invented in Naples[^1].\n\n[^1]: Around 1700.\n\n</article>",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := newConverter()
			if tC.isInline {
				conv.Register.RendererFor(tC.tagName, converter.TagTypeInline, tC.renderFn, converter.PriorityStandard)
			} else {
				conv.Register.RendererFor(tC.tagName, converter.TagTypeBlock, tC.renderFn, converter.PriorityStandard)
			}

			output, err := conv.ConvertString(pizzaInput)
			if err != nil {
				t.Fatal(err)
			}
			if output != tC.expected {
				t.Errorf("expected %q but got %q", tC.expected, output)
			}
		})
	}
}

// The footnotes and the links have separate numbers
func TestWithLinkStyleReferencedIndex(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc: "links in the text and in the note",
			input: `
<p>Pizza was invented in <a href="/naples">Naples</a><sup id="ref1"><a href="#note1">1</a></sup>.</p>
<ol><li id="note1">Around 1700, see the <a href="/history">history</a> of <a href="/naples">Naples</a>. <a href="#ref1">↩</a></li></ol>
<p>Next: <a href="/dough">The dough</a></p>
			`,
			expected: `
Pizza was invented in [Naples][1][^1].

[^1]: Around 1700, see the [history][2] of [Naples][1].

Next: [The dough][3]

[1]: /naples
[2]: /history
[3]: /dough
			`,
		},
		{
			desc: "followed by another link",
			input: `
<p>Pizza<sup id="ref1"><a href="#note1">1</a></sup><a href="/source">source</a></p>
<ol><li id="note1">A note. <a href="#ref1">↩</a></li></ol>
			`,
			expected: `
Pizza[^1][source][1]

[^1]: A note.

[1]: /source
			`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(
						commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
					),
					footnote.NewFootnotePlugin(),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Fatal(err)
			}
			expected := strings.TrimSpace(tC.expected)
			if output != expected {
				t.Errorf("expected %q but got %q", expected, output)
			}
		})
	}
}

// The plugin should only change something if there are footnotes.
func TestNormalContent(t *testing.T) {
	for _, name := range []string{"normal_content", "not_footnotes"} {
		t.Run(name, func(t *testing.T) {
			input, err := os.ReadFile("./testdata/GoldenFiles/" + name + ".in.html")
			if err != nil {
				t.Fatal(err)
			}

			convWithout := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					table.NewTablePlugin(),
				),
			)
			expected, err := convWithout.ConvertString(string(input))
			if err != nil {
				t.Fatal(err)
			}

			output, err := convert(input)
			if err != nil {
				t.Fatal(err)
			}
			if string(output) != expected {
				t.Errorf("expected\n%s\nbut got\n%s", expected, output)
			}
		})
	}
}

// The nodes are not changed, so they can be converted multiple times.
func TestConvertNode_Twice(t *testing.T) {
	doc, err := xhtml.Parse(strings.NewReader(pizzaInput))
	if err != nil {
		t.Fatal(err)
	}

	conv := newConverter()
	expected := "Pizza was invented in Naples[^1].\n\n[^1]: Around 1700."
	for range 2 {
		output, err := conv.ConvertNode(doc)
		if err != nil {
			t.Fatal(err)
		}
		if string(output) != expected {
			t.Errorf("expected %q but got %q", expected, output)
		}
	}
}

// Goldmark should recognize the footnotes, so that converting
// the rendered html again results in the same markdown.
func TestRoundTrip(t *testing.T) {
	// Note: Goldmark moves the notes to the end, keeps the indent of empty lines in code, ... so not every file can be used.
	for _, name := range []string{"goldmark", "github", "pandoc", "contents", "escaping", "wordpress", "markdown_it"} {
		t.Run(name, func(t *testing.T) {
			input, err := os.ReadFile("./testdata/GoldenFiles/" + name + ".in.html")
			if err != nil {
				t.Fatal(err)
			}

			first, err := convert(input)
			if err != nil {
				t.Fatal(err)
			}

			mdParser := parser.New(parser.WithExtensions(extension.NewFootnoteParser()))
			renderer := html.New(html.WithUnsafe(), html.WithExtensions(extension.NewFootnoteHTMLRenderer()))

			var buf bytes.Buffer
			if err := renderer.Render(&buf, first, mdParser.Parse(first)); err != nil {
				t.Fatal(err)
			}

			// Goldmark adds a divider above the notes
			rendered := strings.Replace(buf.String(), "<div class=\"footnotes\" role=\"doc-endnotes\">\n<hr>", "<div class=\"footnotes\" role=\"doc-endnotes\">", 1)

			second, err := convert([]byte(rendered))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(first, second) {
				t.Errorf("expected\n%s\nbut got\n%s\nfor html\n%s", first, second, rendered)
			}
		})
	}
}
