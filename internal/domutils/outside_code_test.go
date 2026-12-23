package domutils

import (
	"slices"
	"testing"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"golang.org/x/net/html"
)

func TestFindOutsideCode(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected []string
	}{
		{"nothing", `<p>text</p>`, nil},
		{"parents before children", `<b id="1"><i id="2"></i></b><p><i id="3"></i></p>`, []string{"1", "2", "3"}},
		{"skip code block", `<b id="1"></b><pre><b id="2"></b></pre><b id="3"></b>`, []string{"1", "3"}},
		{"skip inline code", `<b id="1"><code><i id="2"></i></code></b><kbd><b id="3"></b></kbd>`, []string{"1"}},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			var actual []string
			for _, node := range findOutsideCode(doc, func(node *html.Node) bool {
				name := dom.NodeName(node)
				return name == "b" || name == "i"
			}) {
				actual = append(actual, dom.GetAttributeOr(node, "id", ""))
			}

			if !slices.Equal(actual, run.expected) {
				t.Errorf("expected %v but got %v", run.expected, actual)
			}
		})
	}
}
