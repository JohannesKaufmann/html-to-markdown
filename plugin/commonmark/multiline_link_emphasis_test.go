package commonmark_test

import (
	"bytes"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/strikethrough"
	"github.com/yuin/goldmark/v2/extension"
	goldmarkParser "github.com/yuin/goldmark/v2/parser"
	goldmarkHTML "github.com/yuin/goldmark/v2/renderer/html"
)

func TestMultilineLinkEmphasis(t *testing.T) {
	cases := []struct{ name, input, want, html string }{
		{"strong", `<p><b>Note: <a href="/x">first<br>second</a></b></p>`, "**Note: [first  \nsecond](/x)**", "<p><strong>Note: <a href=\"/x\">first<br>\nsecond</a></strong></p>\n"},
		{"em", `<p><em>Note: <a href="/x">first<br>second</a></em></p>`, "*Note: [first  \nsecond](/x)*", "<p><em>Note: <a href=\"/x\">first<br>\nsecond</a></em></p>\n"},
		{"strike", `<p><del>Note: <a href="/x">first<br>second</a></del></p>`, "~~Note: [first  \nsecond](/x)~~", "<p><del>Note: <a href=\"/x\">first<br>\nsecond</a></del></p>\n"},
		{"nested", `<p><b>Note: <em><a href="/x">first<br>second</a> end</em></b></p>`, "**Note: *[first  \nsecond](/x) end***", "<p><strong>Note: <em><a href=\"/x\">first<br>\nsecond</a> end</em></strong></p>\n"},
		{"blank link line", `<p><b>Note: <a href="/x">first<br><br>second</a></b></p>`, "**Note: [first  \n\\\nsecond](/x)**", "<p><strong>Note: <a href=\"/x\">first<br>\n<br>\nsecond</a></strong></p>\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conv := converter.NewConverter(converter.WithPlugins(base.NewBasePlugin(), commonmark.NewCommonmarkPlugin(), strikethrough.NewStrikethroughPlugin()))
			got, err := conv.ConvertString(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("want %q, got %q", tc.want, got)
			}
			source := []byte(got)
			parser := goldmarkParser.New(goldmarkParser.WithExtensions(extension.NewStrikethroughParser()))
			renderer := goldmarkHTML.New(goldmarkHTML.WithExtensions(extension.NewStrikethroughHTMLRenderer()))
			var rendered bytes.Buffer
			if err := renderer.Render(&rendered, source, parser.Parse(source)); err != nil {
				t.Fatal(err)
			}
			if rendered.String() != tc.html {
				t.Fatalf("want HTML %q, got %q", tc.html, rendered.String())
			}
		})
	}
}
