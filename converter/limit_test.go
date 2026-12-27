package converter_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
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
