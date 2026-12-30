package math

import (
	"bytes"
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"golang.org/x/net/html"
)

func (p *mathPlugin) renderMath(_ converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	if dom.NodeName(n) != "math" {
		return converter.RenderTryNext
	}

	tex := texSource(n)
	if tex == "" {
		// Without the original TeX source the MathML can't be converted back to
		// a markdown math expression, so the markup is kept as it is.
		return renderOriginalMarkup(w, n)
	}

	if isDisplayMath(n) {
		w.WriteString("\n\n")
		w.WriteString(p.display.open)
		w.WriteString("\n")
		w.WriteString(tex)
		w.WriteString("\n")
		w.WriteString(p.display.close)
		w.WriteString("\n\n")

		return converter.RenderSuccess
	}

	w.WriteString(p.inline.open)
	w.WriteString(string(textutils.CollapseToSingleLine([]byte(tex))))
	w.WriteString(p.inline.close)

	return converter.RenderSuccess
}

// texSource returns the original TeX source of the math element or an empty
// string if it is not available.
func texSource(n *html.Node) string {
	// KaTeX (and also e.g. Wikipedia) store the TeX source in an annotation.
	annotation := dom.FindFirstNode(n, func(node *html.Node) bool {
		if dom.NodeName(node) != "annotation" {
			return false
		}

		encoding, _ := dom.GetAttribute(node, "encoding")
		return encoding == "application/x-tex"
	})
	if annotation != nil {
		if tex := strings.TrimSpace(dom.CollectText(annotation)); tex != "" {
			return tex
		}
	}

	// MathJax stores the TeX source in the alttext attribute.
	if alttext, ok := dom.GetAttribute(n, "alttext"); ok {
		if tex := strings.TrimSpace(alttext); tex != "" {
			return tex
		}
	}

	return ""
}

func isDisplayMath(n *html.Node) bool {
	display, _ := dom.GetAttribute(n, "display")

	return display == "block"
}

func renderOriginalMarkup(w converter.Writer, n *html.Node) converter.RenderStatus {
	var buf bytes.Buffer
	if err := html.Render(&buf, n); err != nil {
		return converter.RenderTryNext
	}

	w.Write(buf.Bytes())

	return converter.RenderSuccess
}
