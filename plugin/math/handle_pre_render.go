package math

import (
	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"golang.org/x/net/html"
)

// handlePreRender removes the visual rendering of the math libraries when the
// same math is also present as MathML. Otherwise the content would appear
// twice in the output, because the MathML is already converted to markdown:
//
//	KaTeX:   <span class="katex"><span class="katex-mathml"><math>…</math></span>
//	         <span class="katex-html" aria-hidden="true">…</span></span>
//
//	MathJax: <mjx-container><mjx-math>…</mjx-math>
//	         <mjx-assistive-mml><math>…</math></mjx-assistive-mml></mjx-container>
func (p *mathPlugin) handlePreRender(_ converter.Context, doc *html.Node) {
	visualDuplicates := dom.FindAllNodes(doc, func(node *html.Node) bool {
		if dom.NodeName(node) == "mjx-assistive-mml" {
			// The assistive MathML is kept, so the siblings before it are the
			// visual version (e.g. mjx-math or svg).
			return true
		}

		return dom.HasClass(node, "katex-html")
	})

	for _, duplicate := range visualDuplicates {
		if dom.NodeName(duplicate) == "mjx-assistive-mml" {
			removePreviousSiblings(duplicate)
			continue
		}

		// KaTeX renders the math twice, the MathML comes first.
		previous := dom.PrevSiblingElement(duplicate)
		if previous == nil || !dom.HasClass(previous, "katex-mathml") {
			continue
		}
		// The MathML is only a duplicate when it actually contains math.
		if !dom.ContainsNode(previous, func(node *html.Node) bool {
			return dom.NodeName(node) == "math"
		}) {
			continue
		}

		dom.RemoveNode(duplicate)
	}
}

func removePreviousSiblings(node *html.Node) {
	var siblings []*html.Node
	for sibling := dom.PrevSiblingElement(node); sibling != nil; sibling = dom.PrevSiblingElement(sibling) {
		siblings = append(siblings, sibling)
	}

	for _, sibling := range siblings {
		dom.RemoveNode(sibling)
	}
}
