package table

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	xhtml "golang.org/x/net/html"
)

var (
	gfmParser   = parser.New(parser.WithExtensions(extension.NewTableParser()))
	gfmRenderer = html.New(html.WithUnsafe(), html.WithExtensions(extension.NewTableHTMLRenderer()))
)

// checkTableWithGFM renders the markdown output with a GFM parser (goldmark with tables)
// and checks that it contains the same table as the html input:
// the same rows, the same cells and the same text in every cell.
//
// The text is compared without whitespace, so e.g. "<br>" vs "<br />" does not matter.
// Rows where every cell is empty are ignored (a markdown table always needs a header row).
//
// If the markdown does not contain a table (e.g. because the table was skipped)
// there is nothing to compare.
func checkTableWithGFM(input string, markdown string) error {
	var buf bytes.Buffer
	if err := gfmRenderer.Render(&buf, []byte(markdown), gfmParser.Parse([]byte(markdown))); err != nil {
		return fmt.Errorf("error while rendering the markdown: %w", err)
	}

	got, err := collectTableText(buf.String())
	if err != nil {
		return err
	}
	if got == nil {
		if strings.HasPrefix(strings.TrimSpace(markdown), "|") {
			return fmt.Errorf("the markdown looks like a table but is not recognized as one")
		}
		return nil
	}

	expected, err := collectTableText(input)
	if err != nil {
		return err
	}

	if fmt.Sprintf("%q", expected) != fmt.Sprintf("%q", got) {
		return fmt.Errorf("the rendered table is different\nexpected: %q\nbut got:  %q", expected, got)
	}
	return nil
}

func assertTableWithGFM(t *testing.T, input string, markdown string) {
	t.Helper()

	if err := checkTableWithGFM(input, markdown); err != nil {
		t.Errorf("GFM check: %v\nmarkdown:\n%s", err, markdown)
	}
}

// collectTableText returns the text of every cell of the first table
// (without whitespace). The cells of nested tables belong to their parent cell.
func collectTableText(htmlInput string) ([][]string, error) {
	doc, err := xhtml.Parse(strings.NewReader(htmlInput))
	if err != nil {
		return nil, err
	}

	var table *xhtml.Node
	var find func(n *xhtml.Node)
	find = func(n *xhtml.Node) {
		for c := n.FirstChild; c != nil && table == nil; c = c.NextSibling {
			if c.Type == xhtml.ElementNode && c.Data == "table" {
				table = c
				return
			}
			find(c)
		}
	}
	find(doc)
	if table == nil {
		return nil, nil
	}

	var rows [][]string
	var walk func(n *xhtml.Node)
	walk = func(n *xhtml.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != xhtml.ElementNode {
				continue
			}
			if c.Data == "table" {
				// The rows of a nested table belong to the nested table.
				continue
			}
			if c.Data != "tr" {
				walk(c)
				continue
			}

			var row []string
			var isEmpty = true
			for cell := c.FirstChild; cell != nil; cell = cell.NextSibling {
				if cell.Type == xhtml.ElementNode && (cell.Data == "td" || cell.Data == "th") {
					text := strings.Join(strings.Fields(textContent(cell)), "")
					row = append(row, text)
					if text != "" {
						isEmpty = false
					}
				}
			}
			if !isEmpty {
				rows = append(rows, row)
			}
		}
	}
	walk(table)

	return rows, nil
}

func textContent(n *xhtml.Node) string {
	if n.Type == xhtml.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(textContent(c))
	}
	return b.String()
}

func TestCheckTableWithGFM(t *testing.T) {
	const input = `
<table>
  <tr><th>Name</th><th>Example</th></tr>
  <tr><td>pipe</td><td><code>a | b</code><br>second line</td></tr>
</table>
`
	testCases := []struct {
		desc      string
		markdown  string
		expectErr bool
	}{
		{
			desc: "correct table",
			markdown: `
| Name | Example                       |
|------|-------------------------------|
| pipe | ` + "`a \\| b`" + `<br />second line |
`,
		},
		{
			desc:     "table was skipped",
			markdown: "Name Example\n\npipe `a | b`  \nsecond line",
		},
		{
			desc: "unescaped pipe splits the cell",
			markdown: `
| Name | Example                       |
|------|-------------------------------|
| pipe | ` + "`a | b`" + `<br />second line |
`,
			expectErr: true,
		},
		{
			desc: "newline breaks the row",
			markdown: `
| Name | Example                 |
|------|-------------------------|
| pipe | ` + "`a \\| b`" + `
second line |
`,
			expectErr: true,
		},
		{
			desc: "text is missing",
			markdown: `
| Name | Example     |
|------|-------------|
| pipe | ` + "`a \\| b`" + ` |
`,
			expectErr: true,
		},
		{
			desc:      "looks like a table but is not one",
			markdown:  "| Name | Example |\n| pipe | a |",
			expectErr: true,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			err := checkTableWithGFM(input, tC.markdown)
			if tC.expectErr && err == nil {
				t.Error("expected an error but got none")
			}
			if !tC.expectErr && err != nil {
				t.Errorf("expected no error but got %v", err)
			}
		})
	}
}
