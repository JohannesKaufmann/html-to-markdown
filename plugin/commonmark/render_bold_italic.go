package commonmark

import (
	"bytes"
	"strings"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/domutils"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"golang.org/x/net/html"
)

func (c commonmark) getDelimiter(n *html.Node) []byte {
	var delimiter string
	if nameIsBold(n) {
		delimiter = c.StrongDelimiter
	} else {
		delimiter = c.EmDelimiter
	}

	// An underscore is not recognized inside a word, e.g. "un_believ_able".
	// So there we need to use the asterisk instead.
	if domutils.IsInsideWord(n) {
		delimiter = strings.ReplaceAll(delimiter, "_", "*")
	}

	return []byte(delimiter)
}

func (c commonmark) renderBoldItalic(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	var buf bytes.Buffer
	ctx.RenderChildNodes(ctx, &buf, n)
	if buf.Len() == 0 {
		return converter.RenderSuccess
	}

	// Depending on the options & whether it is bold or italic there
	// is going to be a different delimiter.
	delimiter := c.getDelimiter(n)
	content := buf.Bytes()

	// If there is a newline character between the start and end delimiter
	// the delimiters won't be recognized. Either we remove all newline characters
	// OR on _every_ line we put start & end delimiters.
	content = textutils.DelimiterForEveryLine(content, delimiter)

	w.Write(content)

	return converter.RenderSuccess
}
