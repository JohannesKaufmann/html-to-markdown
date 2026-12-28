package table

import (
	"bytes"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"github.com/JohannesKaufmann/html-to-markdown/v2/marker"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type tableContent struct {
	Alignments []string
	Rows       [][][]byte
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

	headerRowNode := selectHeaderRowNode(node)
	normalRowNodes := selectNormalRowNodes(node, headerRowNode)

	rows := p.collectRows(ctx, headerRowNode, normalRowNodes)
	if len(rows) == 0 {
		return nil
	}

	for i, cells := range rows {
		for j, cell := range cells {
			if containsCodeBlockNewline(cell) {
				// A code block cannot be inside a table cell.
				// This can happen if a renderer (e.g. from another plugin)
				// writes a code block, so we unfortunately cannot convert the table.
				return nil
			}

			if containsNewline(cell) {
				if p.newlineBehavior == NewlineBehaviorPreserve || p.newlineBehavior == NewlineBehaviorHTML {
					rows[i][j] = replaceNewlinesWithBreaks(cell)
					continue
				}
				// We're configured to skip tables with newlines, return nil
				return nil
			}
		}
	}

	return &tableContent{
		Alignments: collectAlignments(headerRowNode, normalRowNodes),
		Rows:       rows,
		Caption:    collectCaption(ctx, node),
	}
}

// Sometimes a cell wants to *span* over multiple columns or/and rows.
// What should be displayed in those other cells?
// Render exactly the same content OR an empty string?
func (p *tablePlugin) getContentForMergedCell(originalContent []byte) []byte {
	if p.spanCellBehavior == SpanBehaviorMirror {
		return originalContent
	}

	return []byte("")
}

func getFirstNode(node *html.Node, nodes ...*html.Node) *html.Node {
	if node != nil {
		return node
	}
	if len(nodes) >= 1 {
		return nodes[0]
	}
	return nil
}

func collectAlignments(headerRowNode *html.Node, rowNodes []*html.Node) []string {
	firstRow := getFirstNode(headerRowNode, rowNodes...)
	if firstRow == nil {
		return nil
	}

	var alignments []string
	for _, cellNode := range collectCells(firstRow) {
		align := cellAlignment(cellNode)
		colSpan := getColSpan(cellNode)

		// The alignment applies to every column that the cell covers.
		for range colSpan {
			alignments = append(alignments, align)
		}
	}

	return alignments
}

// collectCells returns the cells of a row, but not the ones of a nested table.
func collectCells(rowNode *html.Node) []*html.Node {
	return findAllInTable(rowNode, func(node *html.Node) bool {
		name := dom.NodeName(node)
		return name == "th" || name == "td"
	})
}

type tableSize struct {
	rows    int
	columns int
}

// getTableSize returns how many rows and columns the browser would display.
//
// If the last cell of a row covers more columns than the other rows have (e.g. colspan="100"),
// the additional columns are not visible. So the last cell only counts as one column.
func getTableSize(headerRowNode *html.Node, rowNodes []*html.Node) tableSize {
	size := tableSize{
		rows: len(rowNodes) + 1, // there is always a header row
	}

	countColumns := func(rowNode *html.Node) {
		var index int
		for _, cellNode := range collectCells(rowNode) {
			size.columns = max(size.columns, index+1)
			index += getColSpan(cellNode)
		}
	}

	if headerRowNode != nil {
		countColumns(headerRowNode)
	}
	for _, rowNode := range rowNodes {
		countColumns(rowNode)
	}
	return size
}

func (p *tablePlugin) collectCellsInRow(ctx converter.Context, rowIndex int, rowNode *html.Node, size tableSize) ([][]byte, []modification) {
	cellNodes := collectCells(rowNode)

	cellContents := make([][]byte, 0, len(cellNodes))
	modifications := make([]modification, 0)

	if p.newlineBehavior == NewlineBehaviorHTML {
		ctx = ctx.WithValue(ctxKeyBlockAsHTML, true)
	}

	for _, cellNode := range cellNodes {
		var buf bytes.Buffer
		// Note: Only the children are rendered, the cell itself
		// is not written as an html tag by handleRenderBlockInCell.
		ctx.RenderChildNodes(ctx, &buf, cellNode)

		content := buf.Bytes()
		content = bytes.TrimSpace(content)

		// The character "|" inside the content would mistakenly be recognized as part of the table. So we have to escape it.
		//
		// This applies to *every* "|" inside the cell — not just the ones in the text
		// (which are marked by the escaping) but also e.g. inside of inline code,
		// a link title or an image alt. Inside of a table, "\|" is also valid in those places.
		content = bytes.ReplaceAll(content, []byte{byte(marker.MarkerEscaping), '|'}, []byte(`|`))
		content = bytes.ReplaceAll(content, []byte(`|`), []byte(`\|`))
		content = ctx.UnEscapeContent(content)

		// A previous cell with a colspan moves this cell to the right.
		index := len(cellContents)
		cellContents = append(cellContents, content)

		// - - col / row span - - //
		// Like in the browser, a cell can't reach past the end of the table.
		rowSpan := min(getNumberAttributeOr(cellNode, "rowspan", 1), size.rows-rowIndex)
		colSpan := min(getColSpan(cellNode), size.columns-index)

		mergedContent := p.getContentForMergedCell(content)
		for range colSpan - 1 {
			cellContents = append(cellContents, mergedContent)
		}

		mods := calculateModifications(rowIndex, index, rowSpan, colSpan, mergedContent)
		modifications = append(modifications, mods...)
	}

	return cellContents, modifications
}
func (p *tablePlugin) collectRows(ctx converter.Context, headerRowNode *html.Node, rowNodes []*html.Node) [][][]byte {
	rowContents := make([][][]byte, 0, len(rowNodes)+1)
	groupedModifications := make([][]modification, 0)

	size := getTableSize(headerRowNode, rowNodes)

	// - - 1. the header row - - //
	if headerRowNode != nil {
		cells, mods := p.collectCellsInRow(ctx, 0, headerRowNode, size)

		rowContents = append(rowContents, cells)
		groupedModifications = append(groupedModifications, mods)
	} else {
		// There needs to be *header* row so that the table is recognized.
		// So it is better to have an empty header row...
		rowContents = append(rowContents, [][]byte{})
	}

	// - - 2. the normal rows - - //
	for index, rowNode := range rowNodes {
		cells, mods := p.collectCellsInRow(ctx, index+1, rowNode, size)

		rowContents = append(rowContents, cells)
		groupedModifications = append(groupedModifications, mods)
	}

	// Sometimes a cell wants to *span* over multiple columns or/and rows.
	// We collected these modifications and are now applying it,
	// by shifting the cells around.
	rowContents = applyGroupedModifications(rowContents, groupedModifications)

	if p.skipEmptyRows {
		rowContents = removeEmptyRows(rowContents)
	}
	if p.promoteFirstRowToHeader {
		rowContents = removeFirstRowIfEmpty(rowContents)
	}

	return rowContents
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

// cellAlignment returns "left", "center" or "right" for a header cell, or "".
// The align attribute is an enumerated attribute, so its value is ASCII
// case-insensitive and may have surrounding whitespace. An inline
// text-align style wins over the attribute, like in the browser, where
// the attribute is only a presentational hint.
func cellAlignment(cellNode *html.Node) string {
	align := normalizeAlignment(dom.GetAttributeOr(cellNode, "align", ""))

	for _, declaration := range strings.Split(dom.GetAttributeOr(cellNode, "style", ""), ";") {
		property, value, found := strings.Cut(declaration, ":")
		if !found || strings.ToLower(strings.TrimSpace(property)) != "text-align" {
			continue
		}
		value = strings.TrimSpace(strings.ToLower(value))
		value = strings.TrimSpace(strings.TrimSuffix(value, "!important"))
		if styled := normalizeAlignment(value); styled != "" {
			align = styled
		}
	}

	return align
}

func normalizeAlignment(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "left", "center", "right":
		return strings.ToLower(strings.TrimSpace(value))
	}
	return ""
}
