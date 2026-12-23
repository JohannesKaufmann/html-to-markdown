package footnote

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/domutils"
	"golang.org/x/net/html"
)

const stateKeyFootnotes = "footnotes"

// footnotes remembers how the nodes should be rendered. The nodes are not changed,
// so everything that is not rendered as markdown stays the original html.
type footnotes struct {
	// The references (<a> and the <sup> around it) and the notes (<li>)
	labels map[*html.Node]string
	// The lists (<ol>) that only contain notes
	lists map[*html.Node]bool
	// The nodes that are not needed in markdown (e.g. the links back to the reference)
	skipped map[*html.Node]bool
}

func (p *footnotePlugin) handlePreRender(ctx converter.Context, doc *html.Node) {
	converter.SetState(ctx, stateKeyFootnotes, collectFootnotes(doc))
}

func collectFootnotes(doc *html.Node) footnotes {
	result := footnotes{
		labels:  make(map[*html.Node]string),
		lists:   make(map[*html.Node]bool),
		skipped: make(map[*html.Node]bool),
	}

	nodesByID := collectNodesByID(doc)

	// - - 1. the links that could be a reference - - //
	var items []*html.Node
	references := make(map[*html.Node][]*html.Node)
	for _, link := range dom.FindAllNodes(doc, isLink) {
		item := getLinkTarget(nodesByID, link)
		if !isReference(link, item) {
			continue
		}
		if references[item] == nil {
			items = append(items, item)
		}
		references[item] = append(references[item], link)
	}

	// - - 2. the links back - - //
	backlinks := make(map[*html.Node][]*html.Node)
	for _, item := range items {
		for _, link := range dom.FindAllNodes(item, isLink) {
			if isBacklink(getLinkTarget(nodesByID, link), references[item]) {
				backlinks[item] = append(backlinks[item], link)
			}
		}
	}

	// - - 3. the labels, in the order of the references - - //
	var count int
	for _, item := range items {
		list := item.Parent
		if !containsOnlyNotes(list, backlinks) {
			continue
		}
		if !result.lists[list] {
			result.lists[list] = true
			result.skipSeparators(list)
		}

		count++
		label := strconv.Itoa(count)

		result.labels[item] = label
		for _, link := range backlinks[item] {
			result.skipped[link] = true
		}
		for _, link := range references[item] {
			result.labels[link] = label
			if isOnlyChildOfSup(link) {
				// There could be a custom renderer for <sup>
				result.labels[link.Parent] = label
			}
		}
	}

	return result
}

// skipSeparators skips the divider directly in front of the list,
// since it gets generated again when rendering the markdown.
func (f *footnotes) skipSeparators(list *html.Node) {
	node := dom.GetPrevNeighborNodeExcludingOwnChild(list)
	for node != nil {
		isListEnd := node.Type == html.CommentNode && node.Data == domutils.ListEndCommentData

		if dom.NodeName(node) == "hr" || isListEnd {
			f.skipped[node] = true
		} else if node.Type != html.TextNode || isText(node) {
			return
		}

		node = dom.GetPrevNeighborNodeExcludingOwnChild(node)
	}
}

// - - - - - - - - - - - - - - - - - - - - //

func collectNodesByID(doc *html.Node) map[string]*html.Node {
	nodes := make(map[string]*html.Node)
	for _, node := range dom.AllNodes(doc) {
		id := decodeID(dom.GetAttributeOr(node, "id", ""))
		if id == "" {
			continue
		}

		if _, exists := nodes[id]; exists {
			// For example, a page with multiple articles that each have a "fn1".
			// The reference could end up at the note of another article.
			nodes[id] = nil
			continue
		}
		nodes[id] = node
	}
	return nodes
}

func getLinkTarget(nodesByID map[string]*html.Node, link *html.Node) *html.Node {
	href := strings.TrimSpace(dom.GetAttributeOr(link, "href", ""))

	id, found := strings.CutPrefix(href, "#")
	if !found {
		return nil
	}
	return nodesByID[decodeID(id)]
}

// decodeID decodes special characters. For example, "#fn-k%C3%A4se" links to
// the id "fn-käse". But GitHub also encodes the id itself (e.g. "fn-k%c3%a4se").
func decodeID(id string) string {
	decoded, err := url.PathUnescape(id)
	if err != nil {
		return id
	}
	return decoded
}

// isReference checks if the link could be a reference to the item.
func isReference(link *html.Node, item *html.Node) bool {
	if item == nil || dom.NodeName(item) != "li" || !isList(item.Parent) {
		return false
	}

	return isSuperscript(link) &&
		// Inside of code, the reference would just be text
		!hasAncestor(link, isCode) &&
		// Inside of a table cell, the note would just be text
		!hasAncestor(item, isTable)
}

// isSuperscript checks that there is a <sup> around or inside of the link. The text
// would get replaced by the label, so there can't be any other text next to the <sup>.
func isSuperscript(link *html.Node) bool {
	isTextOutside := func(node *html.Node) bool {
		return isText(node) && !hasAncestor(node, isSup)
	}

	return (hasAncestor(link, isSup) || dom.ContainsNode(link, isSup)) &&
		!dom.ContainsNode(link, isTextOutside)
}

// isBacklink checks if the target is one of the references. The id
// is on the link or on the parent, e.g. <sup id="fnref:1"><a>1</a></sup>
func isBacklink(target *html.Node, references []*html.Node) bool {
	return target != nil && slices.ContainsFunc(references, func(link *html.Node) bool {
		return target == link || target == link.Parent
	})
}

func containsOnlyNotes(list *html.Node, backlinks map[*html.Node][]*html.Node) bool {
	for _, child := range dom.AllChildElements(list) {
		if len(backlinks[child]) == 0 || !hasOtherContent(child, backlinks[child]) {
			return false
		}
	}
	return true
}

// hasOtherContent checks that there is something left without the links back.
// For example, the items in a table of contents are only links.
func hasOtherContent(item *html.Node, backlinks []*html.Node) bool {
	isBacklink := func(node *html.Node) bool { return slices.Contains(backlinks, node) }

	return dom.ContainsNode(item, func(node *html.Node) bool {
		return (isText(node) || dom.NodeName(node) == "img") && !hasAncestor(node, isBacklink)
	})
}

// - - - - - - - - - - - - - - - - - - - - //

func hasAncestor(node *html.Node, matchFn func(node *html.Node) bool) bool {
	for p := node.Parent; p != nil; p = p.Parent {
		if matchFn(p) {
			return true
		}
	}
	return false
}

func isOnlyChildOfSup(node *html.Node) bool {
	return node.Parent != nil && isSup(node.Parent) &&
		node.PrevSibling == nil && node.NextSibling == nil
}

func isText(node *html.Node) bool {
	return node.Type == html.TextNode && strings.TrimSpace(node.Data) != ""
}

func isLink(node *html.Node) bool {
	return dom.NodeName(node) == "a"
}
func isSup(node *html.Node) bool {
	return dom.NodeName(node) == "sup"
}
func isTable(node *html.Node) bool {
	return dom.NodeName(node) == "table"
}
func isList(node *html.Node) bool {
	return node != nil && (dom.NodeName(node) == "ol" || dom.NodeName(node) == "ul")
}
func isCode(node *html.Node) bool {
	switch dom.NodeName(node) {
	case "pre", "code", "var", "samp", "kbd", "tt":
		return true
	}
	return false
}
