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
	// The links from the note back to the reference. They are not
	// needed, since "[^1]" already links in both directions.
	backlinks map[*html.Node]bool
}

func (p *footnotePlugin) handlePreRender(ctx converter.Context, doc *html.Node) {
	converter.SetState(ctx, stateKeyFootnotes, collectFootnotes(doc))
}

func collectFootnotes(doc *html.Node) footnotes {
	result := footnotes{
		labels:    make(map[*html.Node]string),
		lists:     make(map[*html.Node]bool),
		backlinks: make(map[*html.Node]bool),
	}

	nodesByID := collectNodesByID(doc)
	textCounts := countTexts(doc)

	references := make(map[*html.Node][]*html.Node)
	for _, link := range dom.FindAllNodes(doc, isSuperscriptLink) {
		if target := getLinkTarget(nodesByID, link); target != nil {
			references[target] = append(references[target], link)
		}
	}

	var count int
	for _, list := range dom.FindAllNodes(doc, isList) {
		backlinks, ok := collectBacklinks(nodesByID, textCounts, list, references)
		if !ok {
			continue
		}

		result.lists[list] = true
		for _, link := range backlinks {
			result.backlinks[link] = true
		}

		for _, item := range dom.AllChildElements(list) {
			count++
			label := strconv.Itoa(count)

			result.labels[item] = label
			for _, link := range references[item] {
				result.labels[link] = label
				if isOnlyChildOfSup(link) {
					// There could be a custom renderer for <sup>
					result.labels[link.Parent] = label
				}
			}
		}
	}

	return result
}

// collectBacklinks returns the links from the notes back to the references.
// If one of the items is not a note, the whole list stays a normal list.
func collectBacklinks(nodesByID map[string]*html.Node, textCounts map[*html.Node]int, list *html.Node, references map[*html.Node][]*html.Node) (backlinks []*html.Node, ok bool) {
	for _, item := range dom.AllChildElements(list) {
		targets := collectBacklinkTargets(textCounts, references[item])

		links := dom.FindAllNodes(item, func(node *html.Node) bool {
			return targets[getLinkTarget(nodesByID, node)]
		})
		if len(links) == 0 || !hasOtherContent(item, links) {
			return nil, false
		}
		backlinks = append(backlinks, links...)
	}
	return backlinks, len(backlinks) > 0
}

// collectBacklinkTargets returns the references and the elements around
// them without any other text, e.g. <sup id="fnref:1"><a>1</a></sup>
func collectBacklinkTargets(textCounts map[*html.Node]int, references []*html.Node) map[*html.Node]bool {
	targets := make(map[*html.Node]bool)
	for _, reference := range references {
		for node := reference; node != nil && !targets[node]; node = node.Parent {
			if textCounts[node] != textCounts[reference] {
				break
			}
			targets[node] = true
		}
	}
	return targets
}

// hasOtherContent checks that there is something left without the links back.
// For example, the items in a table of contents are only links.
func hasOtherContent(item *html.Node, backlinks []*html.Node) bool {
	lookup := make(map[*html.Node]bool)
	for _, link := range backlinks {
		lookup[link] = true
	}
	isBacklink := func(node *html.Node) bool { return lookup[node] }

	return dom.ContainsNode(item, func(node *html.Node) bool {
		isContent := dom.NodeName(node) == "img" || isNonBlankText(node)

		return isContent && !domutils.HasAncestor(node, isBacklink)
	})
}

// - - - - - - - - - - - - - - - - - - - - //

// collectNodesByID uses the first node if there are duplicate ids, like the browser.
func collectNodesByID(doc *html.Node) map[string]*html.Node {
	nodes := make(map[string]*html.Node)
	for _, node := range dom.AllNodes(doc) {
		id := dom.GetAttributeOr(node, "id", "")
		if _, exists := nodes[id]; id != "" && !exists {
			nodes[id] = node
		}
	}
	return nodes
}

// countTexts returns for every node how many texts it contains.
func countTexts(doc *html.Node) map[*html.Node]int {
	counts := make(map[*html.Node]int)

	// By going backwards the children come before their parents.
	for _, node := range slices.Backward(dom.AllNodes(doc)) {
		if isNonBlankText(node) {
			counts[node]++
		}
		if counts[node] > 0 && node.Parent != nil {
			counts[node.Parent] += counts[node]
		}
	}
	return counts
}

// getLinkTarget returns the node that the browser would jump to.
func getLinkTarget(nodesByID map[string]*html.Node, node *html.Node) *html.Node {
	if !isLink(node) {
		return nil
	}

	href := strings.TrimSpace(dom.GetAttributeOr(node, "href", ""))
	id, found := strings.CutPrefix(href, "#")
	if !found {
		return nil
	}

	if target := nodesByID[id]; target != nil {
		return target
	}
	// For example, "#fn-k%C3%A4se" links to the id "fn-käse"
	decoded, err := url.PathUnescape(id)
	if err != nil {
		return nil
	}
	return nodesByID[decoded]
}

// isSuperscriptLink matches <sup><a>1</a></sup> and <a><sup>1</sup></a>
func isSuperscriptLink(node *html.Node) bool {
	if !isLink(node) {
		return false
	}

	if domutils.HasAncestor(node, isSup) {
		return true
	}
	return node.FirstChild != nil && node.FirstChild == node.LastChild && isSup(node.FirstChild)
}

func isOnlyChildOfSup(node *html.Node) bool {
	return node.Parent != nil && isSup(node.Parent) &&
		node.PrevSibling == nil && node.NextSibling == nil
}

func isNonBlankText(node *html.Node) bool {
	return node.Type == html.TextNode && strings.TrimSpace(node.Data) != ""
}

func isLink(node *html.Node) bool {
	return dom.NodeName(node) == "a"
}
func isSup(node *html.Node) bool {
	return dom.NodeName(node) == "sup"
}
func isList(node *html.Node) bool {
	return dom.NodeName(node) == "ol" || dom.NodeName(node) == "ul"
}
