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
// there is nothing to compare. If the outer table was skipped but a nested table
// was converted, the nested table is compared.
func checkTableWithGFM(input string, markdown string) error {
	var buf bytes.Buffer
	if err := gfmRenderer.Render(&buf, []byte(markdown), gfmParser.Parse([]byte(markdown))); err != nil {
		return fmt.Errorf("error while rendering the markdown: %w", err)
	}

	gotTables, err := collectTablesText(buf.String())
	if err != nil {
		return err
	}
	if len(gotTables) == 0 {
		if strings.HasPrefix(strings.TrimSpace(markdown), "|") {
			return fmt.Errorf("the markdown looks like a table but is not recognized as one")
		}
		return nil
	}

	expectedTables, err := collectTablesText(input)
	if err != nil {
		return err
	}

	got := fmt.Sprintf("%q", gotTables[0])
	for _, expected := range expectedTables {
		if fmt.Sprintf("%q", expected) == got {
			return nil
		}
	}
	if len(expectedTables) == 0 {
		return fmt.Errorf("the input does not contain a table")
	}
	return fmt.Errorf("the rendered table is different\nexpected: %q\nbut got:  %s", expectedTables[0], got)
}

func assertTableWithGFM(t *testing.T, input string, markdown string) {
	t.Helper()

	if err := checkTableWithGFM(input, markdown); err != nil {
		t.Errorf("GFM check: %v\nmarkdown:\n%s", err, markdown)
	}
}

// collectTablesText returns the text of every cell (without whitespace)
// for every table, in document order (an outer table before its nested tables).
// The text of a nested table also belongs to the cell of its parent table.
func collectTablesText(htmlInput string) ([][][]string, error) {
	doc, err := xhtml.Parse(strings.NewReader(htmlInput))
	if err != nil {
		return nil, err
	}

	var tables [][][]string
	var find func(n *xhtml.Node)
	find = func(n *xhtml.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == xhtml.ElementNode && c.Data == "table" {
				tables = append(tables, collectTableText(c))
			}
			find(c)
		}
	}
	find(doc)

	return tables, nil
}

// collectTableText returns the text of every cell of the table (without whitespace).
func collectTableText(table *xhtml.Node) [][]string {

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

	return rows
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
		input     string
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
			desc:     "outer table was skipped but the nested table was converted",
			input:    "<table><tr><td>Laptop</td><td><table><tr><th>Weight</th><td>1.2 kg</td></tr></table></td></tr></table>",
			markdown: "Laptop\n\n| Weight | 1.2 kg |\n|--------|--------|",
		},
		{
			desc:      "looks like a table but is not one",
			markdown:  "| Name | Example |\n| pipe | a |",
			expectErr: true,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			in := input
			if tC.input != "" {
				in = tC.input
			}
			err := checkTableWithGFM(in, tC.markdown)
			if tC.expectErr && err == nil {
				t.Error("expected an error but got none")
			}
			if !tC.expectErr && err != nil {
				t.Errorf("expected no error but got %v", err)
			}
		})
	}
}
