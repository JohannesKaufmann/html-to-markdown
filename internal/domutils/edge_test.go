package domutils

import (
	"testing"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"golang.org/x/net/html"
)

func TestIsTextOnly(t *testing.T) {
	runs := map[string]bool{
		// no special meaning
		"span": true, "u": true, "small": true, "font": true,
		// formatting
		"b": true, "strong": true, "em": true, "del": true,

		// with their own syntax
		"a": false, "img": false, "code": false, "kbd": false,
		// end the line
		"br": false, "p": false, "div": false, "li": false, "td": false,
		// unknown
		"my-element": false,
	}
	for name, expected := range runs {
		t.Run(name, func(t *testing.T) {
			node := &html.Node{Type: html.ElementNode, Data: name}

			if actual := isTextOnly(node); actual != expected {
				t.Errorf("expected %v but got %v", expected, actual)
			}
		})
	}
}

func TestFindEdge(t *testing.T) {
	body := tester.Parse(t, `text<b>bold</b><!--comment--><b></b><img/><b><code>code</code></b>`, "")
	childs := dom.AllChildNodes(body)
	childs = append(childs, &html.Node{Type: html.TextNode, Data: ""})

	expected := []string{"text:text", "text:bold", "nil", "nil", "img", "code", "nil"}
	if len(childs) != len(expected) {
		t.Fatalf("expected %d childs but got %d", len(expected), len(childs))
	}

	for i, child := range childs {
		for _, s := range []side{sideStart, sideEnd} {
			if actual := describeNode(findEdge(child, s, isNotTextOnly)); actual != expected[i] {
				t.Errorf("child %d: expected %q but got %q", i, expected[i], actual)
			}
		}
	}
}

func TestFindChildEdge(t *testing.T) {
	runs := []struct {
		desc  string
		input string
		start string
		end   string
	}{
		{"empty", `<b></b>`, "nil", "nil"},
		{"only empty elements", `<b><i></i><!--c--><span></span></b>`, "nil", "nil"},
		{"one text", `<b>one</b>`, "text:one", "text:one"},
		{"whitespace is also content", `<b> <i>one</i> </b>`, "text: ", "text: "},
		{"nested", `<b><i>one</i> two <span><u>three</u></span></b>`, "text:one", "text:three"},
		{"skip empty elements", `<b><i></i>one<u>two</u><!--c--><i></i></b>`, "text:one", "text:two"},
		{"syntax", `<b><a href="/">one</a> two <i><code>three</code></i></b>`, "a", "code"},
		{"syntax not at the edge", `<b>one <code>two</code> three</b>`, "text:one ", "text: three"},
		{"line break", `<b><br/>one<br/></b>`, "br", "br"},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			_, bold := parseAndFindBold(t, run.input)

			if actual := describeNode(findChildEdge(bold, sideStart, isNotTextOnly)); actual != run.start {
				t.Errorf("start: expected %q but got %q", run.start, actual)
			}
			if actual := describeNode(findChildEdge(bold, sideEnd, isNotTextOnly)); actual != run.end {
				t.Errorf("end: expected %q but got %q", run.end, actual)
			}
		})
	}
}

func TestFindNeighbor(t *testing.T) {
	runs := []struct {
		desc   string
		input  string
		before string
		after  string
	}{
		{"nothing", `<b>x</b>`, "nil", "nil"},
		{"text", `one<b>x</b>two`, "text:one", "text:two"},
		{"closest text in sibling", `<u>one<i>two</i></u><b>x</b><u><i>three</i>four</u>`, "text:two", "text:three"},
		{"skip empty siblings", `one<i></i><!--c--><b>x</b><!--c--><i></i>two`, "text:one", "text:two"},
		{"outside of the parents", `one<span><i><b>x</b></i></span>two`, "text:one", "text:two"},
		{"sibling before parent", `one<i>two<b>x</b>three</i>four`, "text:two", "text:three"},

		{"syntax", `<a href="/">one</a><b>x</b><img/>`, "a", "img"},
		{"line break", `one<br/><b>x</b><br/>two`, "br", "br"},
		{"block", `<p>one</p><b>x</b><p>two</p>`, "p", "p"},

		{"not outside of the paragraph", `one<p><b>x</b></p>two`, "nil", "nil"},
		{"not outside of the link", `one<a href="/"><b>x</b></a>two`, "nil", "nil"},
		{"not outside of the table cell", `<table><tr><td>one</td><td><b>x</b></td><td>two</td></tr></table>`, "nil", "nil"},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			_, bold := parseAndFindBold(t, run.input)

			if actual := describeNode(findNeighbor(bold, sideStart)); actual != run.before {
				t.Errorf("before: expected %q but got %q", run.before, actual)
			}
			if actual := describeNode(findNeighbor(bold, sideEnd)); actual != run.after {
				t.Errorf("after: expected %q but got %q", run.after, actual)
			}
		})
	}
}

func TestTouchesWord(t *testing.T) {
	runs := []struct {
		desc   string
		input  string
		before bool
		after  bool
	}{
		{"nothing", `<b>x</b>`, false, false},
		{"words", `one<b>x</b>two`, true, true},
		{"spaces", `one <b>x</b> two`, false, false},
		{"punctuation", `(<b>x</b>)`, false, false},
		{"only the closest character counts", `one.<b>x</b>two.`, false, true},
		{"syntax", `<a href="/">one</a><b>x</b><code>two</code>`, false, false},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			_, bold := parseAndFindBold(t, run.input)

			if actual := touchesWord(bold, sideStart); actual != run.before {
				t.Errorf("before: expected %v but got %v", run.before, actual)
			}
			if actual := touchesWord(bold, sideEnd); actual != run.after {
				t.Errorf("after: expected %v but got %v", run.after, actual)
			}
			if actual := IsInsideWord(bold); actual != (run.before || run.after) {
				t.Errorf("inside word: expected %v but got %v", run.before || run.after, actual)
			}
		})
	}
}

func TestIsWordRuneAndIsPunctuationRune(t *testing.T) {
	runs := []struct {
		desc          string
		runes         string
		isWord        bool
		isPunctuation bool
	}{
		{"letters and digits", "aZ09äß中です", true, false},
		{"whitespace", " \t\n\u00a0\u3000", false, false},
		{"zero width space is not whitespace", "\u200b", true, false},
		{"all ascii punctuation", "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", false, true},
		{"unicode punctuation", "“”…–。、「」", false, true},
		// Depends on the markdown parser, so we need to be careful in both cases
		{"unicode symbols", "€£©×→🎉", true, true},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			for _, r := range run.runes {
				if actual := isWordRune(r); actual != run.isWord {
					t.Errorf("isWordRune(%q): expected %v but got %v", r, run.isWord, actual)
				}
				if actual := isPunctuationRune(r); actual != run.isPunctuation {
					t.Errorf("isPunctuationRune(%q): expected %v but got %v", r, run.isPunctuation, actual)
				}
			}
		})
	}
}
