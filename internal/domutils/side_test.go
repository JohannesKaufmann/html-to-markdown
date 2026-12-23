package domutils

import (
	"testing"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"golang.org/x/net/html"
)

// parseAndFindBold returns the body and the first "b" element of it.
func parseAndFindBold(t *testing.T, input string) (doc *html.Node, bold *html.Node) {
	t.Helper()

	doc = tester.Parse(t, input, "")
	bold = dom.FindFirstNode(doc, func(node *html.Node) bool {
		return dom.NodeName(node) == "b"
	})
	if bold == nil {
		t.Fatalf("the input %q needs to contain a 'b' element", input)
	}
	return doc, bold
}

// describeNode returns the text of a text node or the name of an element.
func describeNode(node *html.Node) string {
	if node == nil {
		return "nil"
	}
	if node.Type == html.TextNode {
		return "text:" + node.Data
	}
	return dom.NodeName(node)
}

func TestSide(t *testing.T) {
	if sideStart.opposite() != sideEnd || sideEnd.opposite() != sideStart {
		t.Error("expected start and end to be the opposite of each other")
	}
}

func TestSiblingOnAndChildOn(t *testing.T) {
	_, bold := parseAndFindBold(t, `<i>1</i><b>2<u>3</u>4</b><s>5</s>`)

	runs := []struct {
		desc     string
		node     *html.Node
		expected string
	}{
		{"sibling before", siblingOn(bold, sideStart), "i"},
		{"sibling after", siblingOn(bold, sideEnd), "s"},
		{"no sibling before", siblingOn(bold.PrevSibling, sideStart), "nil"},
		{"no sibling after", siblingOn(bold.NextSibling, sideEnd), "nil"},

		{"first child", childOn(bold, sideStart), "text:2"},
		{"last child", childOn(bold, sideEnd), "text:4"},
		{"no first child", childOn(bold.FirstChild, sideStart), "nil"},
		{"no last child", childOn(bold.FirstChild, sideEnd), "nil"},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			if actual := describeNode(run.node); actual != run.expected {
				t.Errorf("expected %q but got %q", run.expected, actual)
			}
		})
	}
}

func TestInsertTextOn(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		side     side
		expected string
	}{
		{
			desc:  "extend the text before",
			input: `one<b>two</b>three`,
			side:  sideStart,
			expected: `
├─body
│ ├─#text "oneX"
│ ├─b
│ │ ├─#text "two"
│ ├─#text "three"
			`,
		},
		{
			desc:  "extend the text after",
			input: `one<b>two</b>three`,
			side:  sideEnd,
			expected: `
├─body
│ ├─#text "one"
│ ├─b
│ │ ├─#text "two"
│ ├─#text "Xthree"
			`,
		},
		{
			desc:  "new text before because there is no sibling",
			input: `<b>two</b>`,
			side:  sideStart,
			expected: `
├─body
│ ├─#text "X"
│ ├─b
│ │ ├─#text "two"
			`,
		},
		{
			desc:  "new text after because there is no sibling",
			input: `<b>two</b>`,
			side:  sideEnd,
			expected: `
├─body
│ ├─b
│ │ ├─#text "two"
│ ├─#text "X"
			`,
		},
		{
			desc:  "new text between the elements (start)",
			input: `<i>one</i><b>two</b><i>three</i>`,
			side:  sideStart,
			expected: `
├─body
│ ├─i
│ │ ├─#text "one"
│ ├─#text "X"
│ ├─b
│ │ ├─#text "two"
│ ├─i
│ │ ├─#text "three"
			`,
		},
		{
			desc:  "new text between the elements (end)",
			input: `<i>one</i><b>two</b><i>three</i>`,
			side:  sideEnd,
			expected: `
├─body
│ ├─i
│ │ ├─#text "one"
│ ├─b
│ │ ├─#text "two"
│ ├─#text "X"
│ ├─i
│ │ ├─#text "three"
			`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc, bold := parseAndFindBold(t, run.input)

			insertTextOn(bold, run.side, "X")

			tester.ExpectRepresentation(t, doc, "output", run.expected)
		})
	}
}

func TestRuneOn(t *testing.T) {
	runs := []struct {
		input string
		start rune
		end   rune
	}{
		{"a", 'a', 'a'},
		{"abc", 'a', 'c'},
		{"「中」", '「', '」'},
		{" a\u00a0", ' ', '\u00a0'},
	}
	for _, run := range runs {
		t.Run(run.input, func(t *testing.T) {
			if actual := runeOn(run.input, sideStart); actual != run.start {
				t.Errorf("start: expected %q but got %q", run.start, actual)
			}
			if actual := runeOn(run.input, sideEnd); actual != run.end {
				t.Errorf("end: expected %q but got %q", run.end, actual)
			}
		})
	}
}

func TestCutCharacterOn(t *testing.T) {
	runs := []struct {
		desc  string
		input string

		start     string
		startRest string

		end     string
		endRest string
	}{
		{"empty", "", "", "", "", ""},
		{"one character", ".", ".", "", ".", ""},
		{"ascii", "(new)", "(", "new)", ")", "(new"},
		{"multiple bytes", "「中」", "「", "中」", "」", "「中"},
		{"emoji with skin tone", "👍🏽a👍🏽", "👍🏽", "a👍🏽", "👍🏽", "👍🏽a"},
		{"joined emoji", "👨‍👩‍👧a👨‍👩‍👧", "👨‍👩‍👧", "a👨‍👩‍👧", "👨‍👩‍👧", "👨‍👩‍👧a"},
		{"flags next to each other", "🇩🇪🇦🇹", "🇩🇪", "🇦🇹", "🇦🇹", "🇩🇪"},
		{"invalid utf-8", "\xffa\xff", "\xff", "a\xff", "\xff", "\xffa"},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			character, rest := cutCharacterOn(run.input, sideStart)
			if character != run.start || rest != run.startRest {
				t.Errorf("start: expected %q and %q but got %q and %q", run.start, run.startRest, character, rest)
			}

			character, rest = cutCharacterOn(run.input, sideEnd)
			if character != run.end || rest != run.endRest {
				t.Errorf("end: expected %q and %q but got %q and %q", run.end, run.endRest, character, rest)
			}
		})
	}
}
