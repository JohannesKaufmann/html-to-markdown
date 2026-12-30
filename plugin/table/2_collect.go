package table

import (
	"bytes"
	"slices"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"github.com/JohannesKaufmann/html-to-markdown/v2/marker"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type tableContent struct {
	Alignments []string
	Rows       [][]*cell
	Caption    []byte
}

func containsNewline(b []byte) bool {
	return bytes.Contains(b, []byte("\n"))
}

// containsCodeBlockNewline checks for the newlines of a code block.
// They are only replaced with real newlines at the very end
// (after the table was rendered) so they would break the table.
func containsCodeBlockNewline(b []byte) bool {
	return bytes.Contains(b, marker.BytesMarkerCodeBlockNewline)
}

// replaceNewlinesWithBreaks replaces the newlines with "<br />" tags.
//
// A "<br>" is rendered as a markdown hard line break ("  \n"). The trailing
// spaces are only needed for the markdown syntax, so we remove them.
//
// Between two paragraphs (or other blocks) there is an empty line.
// Multiple empty lines are reduced to one, so that the gap is always
// the same: "first<br /><br />second".
func replaceNewlinesWithBreaks(content []byte) []byte {
	lines := bytes.Split(content, []byte("\n"))
	for i := range lines {
		lines[i] = bytes.TrimRight(lines[i], " ")
	}
	content = bytes.Join(lines, []byte("\n"))
	content = textutils.TrimConsecutiveNewlines(content)

	return bytes.ReplaceAll(content, []byte("\n"), []byte("<br />"))
}

func hasProblematicChildNode(node *html.Node) bool {
	problematicNode := dom.FindFirstNode(node, func(n *html.Node) bool {
		return blockTagsWithoutSingleLine[dom.NodeName(n)]
	})

	return problematicNode != nil
}

func hasProblematicParentNode(node *html.Node) bool {
	p := node.Parent

	for p != nil {
		name := dom.NodeName(p)
		if name == "a" {
			return true
		}
		if name == "strong" || name == "b" {
			return true
		}
		if name == "em" || name == "i" {
			return true
		}
		if name == "del" || name == "s" || name == "strike" {
			return true
		}

		p = p.Parent
	}

	return false
}
func (p *tablePlugin) collectTableContent(ctx converter.Context, node *html.Node) *tableContent {
	if role := dom.GetAttributeOr(node, "role", ""); role == "presentation" {
		// In HTML-Emails many tables are used. Oftentimes these tables are nested
		// which is not possible with markdown. But these tables are mostly used
		// for *layout purposes* rather than displaying actual tabular data.
		if !p.convertPresentationTables {
			// So lets skip those with role="presentation" and focus on real tables...
			return nil
		}
	}
	if p.newlineBehavior != NewlineBehaviorHTML && hasProblematicChildNode(node) {
		// There are certain nodes (e.g. <hr />) that cannot be in a table.
		// If we found one, we unfortunately cannot convert the table.
		// (With NewlineBehaviorHTML they are rendered as html tags instead.)
		//
		// Note: It is okay for a block node (e.g. <div>) to be in a table.
		//       However once it causes multiple lines, it does not work anymore.
		//       For that we have the `containsNewline` check below.
		return nil
	}

	if hasProblematicParentNode(node) {
		// There are certain parent nodes (e.g. <a>) that cannot contain a table.
		// We would break the rendering of the link, so we unfortunately cannot convert the table.
		return nil
	}

	// - - - The table, like in the browser - - - //
	sections := selectSections(node)

	cellsPerRow, ok := p.collectCells(ctx, sections)
	if !ok {
		// The content of a cell does not fit into a table, so we unfortunately cannot convert the table.
		return nil
	}
	rows, ok := p.placeCells(cellsPerRow)
	if !ok {
		// The table is too large, so we unfortunately cannot convert the table.
		return nil
	}

	// - - - The special cases for markdown - - - //
	for len(rows) > 0 && len(rows[0]) == 0 {
		// A row without any cells is not displayed by the browser,
		// so the header can also be in one of the next rows.
		rows = rows[1:]
	}
	alignments := collectAlignments(rows)

	if len(rows) == 0 || !isHeaderRow(rows[0]) {
		// There needs to be a *header* row so that the table is recognized.
		// If there is none it is better to have an empty header row...
		rows = slices.Insert(rows, 0, []*cell{})
	}
	if p.skipEmptyRows {
		rows = removeEmptyRows(rows)
	}
	if p.promoteFirstRowToHeader {
		rows = removeFirstRowIfEmpty(rows)
	}
	if len(rows) == 0 {
		return nil
	}

	return &tableContent{
		Alignments: alignments,
		Rows:       rows,
		Caption:    collectCaption(ctx, node),
	}
}

func isHeaderRow(cells []*cell) bool {
	return slices.ContainsFunc(cells, func(c *cell) bool { return c.isHeader })
}

// collectAlignments uses the first row, since markdown only has one alignment per column.
func collectAlignments(rows [][]*cell) []string {
	if len(rows) == 0 {
		return nil
	}

	// The alignment applies to every column that the cell covers.
	alignments := make([]string, 0, len(rows[0]))
	for _, c := range rows[0] {
		alignments = append(alignments, c.align)
	}
	return alignments
}

// collectCells returns the cells of every row.
// It returns false if there is a cell that does not fit into a table.
func (p *tablePlugin) collectCells(ctx converter.Context, sections [][]*html.Node) ([][]*cell, bool) {
	var cellsPerRow [][]*cell
	for _, rowNodes := range sections {
		for i, rowNode := range rowNodes {
			rowsLeft := len(rowNodes) - i // in this section, including this row

			var cells []*cell
			for _, cellNode := range selectCellNodes(rowNode) {
				content, ok := p.renderCell(ctx, cellNode)
				if !ok {
					return nil, false
				}

				cells = append(cells, &cell{
					content:  content,
					width:    cellWidth(content),
					align:    dom.GetAttributeOr(cellNode, "align", ""),
					isHeader: isHeaderCell(rowNode, cellNode),
					rowSpan:  getRowSpan(cellNode, rowsLeft),
					colSpan:  getColSpan(cellNode),
				})
			}
			cellsPerRow = append(cellsPerRow, cells)
		}
	}
	return cellsPerRow, true
}

// renderCell returns false if the content does not fit into a table cell.
func (p *tablePlugin) renderCell(ctx converter.Context, cellNode *html.Node) (content []byte, ok bool) {
	if p.newlineBehavior == NewlineBehaviorHTML {
		ctx = ctx.WithValue(ctxKeyBlockAsHTML, true)
	}

	var buf bytes.Buffer
	// Note: Only the children are rendered, the cell itself
	// is not written as an html tag by handleRenderBlockInCell.
	ctx.RenderChildNodes(ctx, &buf, cellNode)

	content = bytes.TrimSpace(buf.Bytes())

	// The character "|" inside the content would mistakenly be recognized as part of the table. So we have to escape it.
	//
	// This applies to *every* "|" inside the cell — not just the ones in the text
	// (which are marked by the escaping) but also e.g. inside of inline code,
	// a link title or an image alt. Inside of a table, "\|" is also valid in those places.
	content = bytes.ReplaceAll(content, []byte{byte(marker.MarkerEscaping), '|'}, []byte(`|`))
	content = bytes.ReplaceAll(content, []byte(`|`), []byte(`\|`))
	content = ctx.UnEscapeContent(content)

	if containsCodeBlockNewline(content) {
		// A code block cannot be inside a table cell. This can happen
		// if a renderer (e.g. from another plugin) writes a code block.
		return nil, false
	}
	if containsNewline(content) {
		if p.newlineBehavior != NewlineBehaviorPreserve && p.newlineBehavior != NewlineBehaviorHTML {
			// We're configured to skip tables with newlines
			return nil, false
		}
		content = replaceNewlinesWithBreaks(content)
	}
	return content, true
}

func collectCaption(ctx converter.Context, node *html.Node) []byte {
	captionNode := findFirstInTable(node, func(node *html.Node) bool {
		return node.DataAtom == atom.Caption
	})
	if captionNode == nil {
		return nil
	}

	var buf bytes.Buffer
	ctx.RenderNodes(ctx, &buf, captionNode)

	content := buf.Bytes()
	content = bytes.TrimSpace(content)

	return content
}
