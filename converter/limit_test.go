package converter_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"golang.org/x/net/html"
)

func newLimitConverter() *converter.Converter {
	return converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
		),
	)
}

func TestLimit(t *testing.T) {
	testCases := []struct {
		desc  string
		input string

		expectedSize int
		expectedErr  error
	}{
		{
			desc:         "normal paragraphs",
			input:        strings.Repeat("<p>some text</p>", 1000),
			expectedSize: 10_998,
		},
		{
			// The script is not part of the output, but still needs to be processed.
			desc:        "large script that gets removed",
			input:       "<p>some text</p><script>" + strings.Repeat("a", 21_000_000) + "</script>",
			expectedErr: converter.ErrTooLarge,
		},
		{
			// Every blockquote copies the content of the blockquotes inside of it.
			desc:        "nested blockquotes with many lines",
			input:       strings.Repeat("<blockquote>", 400) + strings.Repeat("x<br>", 1000),
			expectedErr: converter.ErrTooLarge,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			output, err := newLimitConverter().ConvertString(tC.input)
			if !errors.Is(err, tC.expectedErr) {
				t.Errorf("expected error %v but got %v", tC.expectedErr, err)
			}
			if len(output) != tC.expectedSize {
				t.Errorf("expected size %d but got %d (input %d)", tC.expectedSize, len(output), len(tC.input))
			}
		})
	}
}

func TestWithMaxBytes(t *testing.T) {
	const defaultMaxBytes = 20_000_000

	testCases := []struct {
		desc     string
		maxBytes int64

		// The size of the text in the html and how much is written for it
		documentSize int
		writtenSize  int

		expectedErr error
	}{
		{desc: "at the limit", maxBytes: 100, documentSize: 100, writtenSize: 100},
		{desc: "document above the limit", maxBytes: 100, documentSize: 101, writtenSize: 0, expectedErr: converter.ErrTooLarge},
		{desc: "output above the limit", maxBytes: 100, documentSize: 0, writtenSize: 101, expectedErr: converter.ErrTooLarge},

		{desc: "at the default limit", maxBytes: 0, documentSize: defaultMaxBytes, writtenSize: defaultMaxBytes},
		{desc: "above the default limit", maxBytes: 0, documentSize: 0, writtenSize: defaultMaxBytes + 1, expectedErr: converter.ErrTooLarge},
		{desc: "negative uses the default limit", maxBytes: -1, documentSize: 0, writtenSize: defaultMaxBytes + 1, expectedErr: converter.ErrTooLarge},
		{desc: "above the default limit but the option is higher", maxBytes: defaultMaxBytes * 2, documentSize: defaultMaxBytes + 1, writtenSize: defaultMaxBytes + 1},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter()
			conv.Register.Renderer(func(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
				w.WriteString(strings.Repeat("a", tC.writtenSize))
				return converter.RenderSuccess
			}, converter.PriorityStandard)

			doc := &html.Node{Type: html.ElementNode, Data: strings.Repeat("a", tC.documentSize)}
			output, err := conv.ConvertNode(doc, converter.WithMaxBytes(tC.maxBytes))
			if !errors.Is(err, tC.expectedErr) {
				t.Fatalf("expected error %v but got %v", tC.expectedErr, err)
			}
			if err == nil && len(output) != tC.writtenSize {
				t.Errorf("expected size %d but got %d", tC.writtenSize, len(output))
			}
		})
	}
}
