package domutils

import (
	"context"
	"strconv"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

// RemoveLineNumberTables removes the line numbers of code blocks.
//
// Many syntax highlighters (e.g. Hexo, Hugo, Pygments, Rouge) render line numbers
// in a separate table cell next to the code:
//
//	<table>
//	  <tr>
//	    <td class="gutter"><pre>1<br>2</pre></td>
//	    <td class="code"><pre>line 1<br>line 2</pre></td>
//	  </tr>
//	</table>
//
// Converted as-is, the line numbers would end up as a separate code block
// (or even inside the code). So we replace the table with just the code.
func RemoveLineNumberTables(ctx context.Context, doc *html.Node) {
	tables := dom.FindAllNodes(doc, func(n *html.Node) bool {
		return dom.NodeName(n) == "table"
	})

	for _, table := range tables {
		codeCell := getCodeCellOfLineNumberTable(table)
		if codeCell == nil {
			continue
		}

		codePre := dom.FindFirstNode(codeCell, nameIsPre)
		if !hasCodeLanguage(codePre) {
			if lang := getLanguageFromWrapper(table); lang != "" {
				addClass(codePre, "language-"+lang)
			}
		}

		replacement := codeCell
		if hasAncestor(table, nameIsPre) {
			// The table is already inside a <pre> (e.g. Jekyll's highlight tag),
			// so we don't need another <pre>.
			replacement = codePre
		}
		replaceWithChildren(table, replacement)
	}
}

func nameIsPre(n *html.Node) bool {
	return dom.NodeName(n) == "pre"
}

// getCodeCellOfLineNumberTable returns the cell containing the code
// if the table only consists of a line number cell and a code cell.
func getCodeCellOfLineNumberTable(table *html.Node) *html.Node {
	rows := dom.FindAllNodes(table, func(n *html.Node) bool {
		return dom.NodeName(n) == "tr"
	})
	if len(rows) != 1 {
		return nil
	}

	var cells []*html.Node
	for _, child := range dom.AllChildElements(rows[0]) {
		name := dom.NodeName(child)
		if name == "td" || name == "th" {
			cells = append(cells, child)
		}
	}
	if len(cells) != 2 {
		return nil
	}

	gutterCell, codeCell := cells[0], cells[1]
	if !dom.ContainsNode(gutterCell, nameIsPre) || !dom.ContainsNode(codeCell, nameIsPre) {
		return nil
	}
	if !isConsecutiveLineNumbers(gutterCell) {
		return nil
	}
	return codeCell
}

// isConsecutiveLineNumbers checks that the node only contains
// ascending line numbers, e.g. "1 2 3" or "14 15 16".
func isConsecutiveLineNumbers(node *html.Node) bool {
	var text strings.Builder
	var collect func(*html.Node)
	collect = func(n *html.Node) {
		if n.Type == html.TextNode {
			text.WriteString(n.Data)
		}
		// The numbers are often in separate elements without any whitespace
		// between them (e.g. <span>1</span><br><span>2</span>).
		text.WriteString("\n")

		for child := n.FirstChild; child != nil; child = child.NextSibling {
			collect(child)
		}
	}
	collect(node)

	fields := strings.Fields(text.String())
	if len(fields) == 0 {
		return false
	}
	for i, field := range fields {
		num, err := strconv.Atoi(field)
		if err != nil || num < 0 {
			return false
		}
		if i == 0 {
			continue
		}
		previous, _ := strconv.Atoi(fields[i-1])
		if num != previous+1 {
			return false
		}
	}
	return true
}

// getLanguageFromClass returns the language of a "language-go" or "lang-go" class.
func getLanguageFromClass(n *html.Node) string {
	for _, class := range dom.GetClasses(n) {
		if lang, ok := strings.CutPrefix(class, "language-"); ok {
			return lang
		}
		if lang, ok := strings.CutPrefix(class, "lang-"); ok {
			return lang
		}
	}
	return ""
}

func hasCodeLanguage(pre *html.Node) bool {
	return dom.ContainsNode(pre, func(n *html.Node) bool {
		name := dom.NodeName(n)
		return (name == "pre" || name == "code") && getLanguageFromClass(n) != ""
	})
}

// getLanguageFromWrapper looks at the elements around the table for the language, e.g.
// <figure class="highlight go"> (Hexo) or <div class="language-py highlight"> (MkDocs).
func getLanguageFromWrapper(table *html.Node) string {
	const maxDepth = 3

	node := table.Parent
	for depth := 0; node != nil && depth < maxDepth; depth++ {
		if lang := getLanguageFromClass(node); lang != "" {
			return lang
		}

		classes := dom.GetClasses(node)
		if len(classes) == 2 && classes[0] == "highlight" {
			return classes[1]
		}

		node = node.Parent
	}
	return ""
}

func hasAncestor(node *html.Node, matchFn func(*html.Node) bool) bool {
	for p := node.Parent; p != nil; p = p.Parent {
		if matchFn(p) {
			return true
		}
	}
	return false
}

func addClass(node *html.Node, class string) {
	for i, attr := range node.Attr {
		if attr.Key == "class" {
			node.Attr[i].Val = strings.TrimSpace(attr.Val + " " + class)
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: "class", Val: class})
}

// replaceWithChildren replaces the target node with the children of the source node.
func replaceWithChildren(target, source *html.Node) {
	for _, child := range dom.AllChildNodes(source) {
		source.RemoveChild(child)
		target.Parent.InsertBefore(child, target)
	}
	dom.RemoveNode(target)
}
