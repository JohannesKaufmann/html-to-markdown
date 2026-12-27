package commonmark

import (
	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/domutils"
	"golang.org/x/net/html"
)

func nameIsBold(node *html.Node) bool {
	name := dom.NodeName(node)
	return name == "strong" || name == "b"
}
func nameIsItalic(node *html.Node) bool {
	name := dom.NodeName(node)
	return name == "em" || name == "i"
}

func nameIsBoldOrItalic(node *html.Node) bool {
	return nameIsBold(node) || nameIsItalic(node)
}

// nameIsFormatting is true for the elements that only change how their text looks.
func nameIsFormatting(node *html.Node) bool {
	switch dom.NodeName(node) {
	case "u", "s", "strike", "del", "ins", "mark", "small", "big", "font":
		return true
	}
	return nameIsBoldOrItalic(node)
}
func nameIsBothBoldOrItalic(a, b *html.Node) bool {
	if nameIsBold(a) && nameIsBold(b) {
		return true
	}
	if nameIsItalic(a) && nameIsItalic(b) {
		return true
	}

	return false
}

// needsMerge checks if two elements that follow each other can't stay separate,
// since there would be too many delimiters next to each other.
//
// For bold next to italic that is only a problem if they are also nested:
//   - "**bold***italic*" is recognized
//   - "**bold *both****italic*" is NOT recognized
//
// The parents are all the elements that contain bold or italic.
func needsMerge(parents map[*html.Node]bool, a, b *html.Node) bool {
	if !nameIsBoldOrItalic(a) || !nameIsBoldOrItalic(b) {
		return false
	}

	return nameIsBothBoldOrItalic(a, b) ||
		parents[a] || parents[b]
}

// collectParents returns all the elements that contain a matching node.
func collectParents(doc *html.Node, matchFn func(*html.Node) bool) map[*html.Node]bool {
	parents := make(map[*html.Node]bool)
	for _, node := range dom.FindAllNodes(doc, matchFn) {
		for p := node.Parent; p != nil && !parents[p]; p = p.Parent {
			parents[p] = true
		}
	}
	return parents
}

func nameIsPre(node *html.Node) bool {
	name := dom.NodeName(node)
	return name == "pre"
}
func nameIsInlineCode(node *html.Node) bool {
	name := dom.NodeName(node)
	return name == "code" || name == "var" || name == "samp" || name == "kbd" || name == "tt"
}

// nameIsInlineCodeOutsidePre is used for merging adjacent code tags.
// Inside a pre the code tags are often used for separate lines,
// e.g. <pre><code>a</code><code>b</code></pre>, so they should not be merged.
func nameIsInlineCodeOutsidePre(node *html.Node) bool {
	if !nameIsInlineCode(node) {
		return false
	}
	for p := node.Parent; p != nil; p = p.Parent {
		if nameIsPre(p) {
			return false
		}
	}
	return true
}

func nameIsBothInlineCodeOutsidePre(a, b *html.Node) bool {
	return nameIsInlineCodeOutsidePre(a) && nameIsInlineCodeOutsidePre(b)
}

func nameIsLink(node *html.Node) bool {
	return dom.NodeName(node) == "a"
}

func nameIsLinkImageOrCode(node *html.Node) bool {
	return nameIsLink(node) || dom.NodeName(node) == "img" || nameIsInlineCode(node)
}

func nameIsBothLink(a, b *html.Node) bool {
	return dom.NodeName(a) == "a" && dom.NodeName(b) == "a"
}

func nameIsHeading(node *html.Node) bool {
	name := dom.NodeName(node)

	if name == "h1" || name == "h2" || name == "h3" || name == "h4" || name == "h5" || name == "h6" {
		return true
	}
	return false
}

// func nameIsBlockquote(node *html.Node) bool {
// 	return dom.NodeName(node) == "blockquote"
// }

func (c *commonmark) handlePreRender(ctx converter.Context, doc *html.Node) {
	domutils.RenameFakeSpans(ctx, doc)
	// Note: Should run before the images without a src are removed
	domutils.UseImageSrcset(ctx, doc)
	domutils.RemoveEmptyImages(ctx, doc)

	// domutils.SplitUp(ctx, doc, nameIsBoldOrItalic, nameIsLink, atom.Span)

	// domutils.SplitUp(ctx, doc, nameIsLink, nameIsHeading, atom.Div)
	// domutils.SplitUp(ctx, doc, nameIsLink, nameIsBlockquote, atom.Div)

	// - - - Bold / Italic - - - //
	domutils.RemoveEmptyElements(ctx, doc, nameIsFormatting)
	domutils.RemoveRedundant(doc, nameIsBothBoldOrItalic)
	domutils.MergeAdjacent(doc, nameIsBothBoldOrItalic)
	parents := collectParents(doc, nameIsBoldOrItalic)
	domutils.MergeAdjacent(doc, func(a, b *html.Node) bool {
		return needsMerge(parents, a, b)
	})
	// Merging bold into italic can cause italic inside of italic
	domutils.RemoveRedundant(doc, nameIsBothBoldOrItalic)

	domutils.MovePunctuation(ctx, doc, nameIsBoldOrItalic)

	// - - - Code - - - //
	domutils.RemoveLineNumberTables(ctx, doc)
	domutils.RemoveEmptyCode(ctx, doc)
	domutils.SwapTags(ctx, doc, nameIsInlineCode, nameIsPre)
	domutils.MergeAdjacent(doc, nameIsBothInlineCodeOutsidePre)

	// - - - Link - - - //
	domutils.RemoveRedundant(doc, nameIsBothLink)
	domutils.SwapTags(ctx, doc, nameIsBoldOrItalic, nameIsLink)

	// Note: Should run after the bold & link tags are swapped
	domutils.AddSpace(ctx, doc, nameIsBoldOrItalic, nameIsLinkImageOrCode)

	// - - - Heading - - - //
	domutils.SwapTags(ctx, doc, nameIsLink, nameIsHeading)
	domutils.LeafBlockAlternatives(ctx, doc)

	// - - - List - - - //
	domutils.MoveListItems(ctx, doc)
}
