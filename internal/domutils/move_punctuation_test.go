package domutils

import (
	"context"
	"strings"
	"testing"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"golang.org/x/net/html"
)

func TestMovePunctuation(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		// - - - moved - - - //
		{
			desc:  "at the end",
			input: `<b>Note:</b>please read`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "Note"
│ ├─#text ":please read"
			`,
		},
		{
			desc:  "at the start and end",
			input: `the price<b>(incl. VAT)</b>is final`,
			expected: `
├─body
│ ├─#text "the price("
│ ├─b
│ │ ├─#text "incl. VAT"
│ ├─#text ")is final"
			`,
		},
		{
			desc:  "only the side that touches a word",
			input: `the <b>(new)</b>price`,
			expected: `
├─body
│ ├─#text "the "
│ ├─b
│ │ ├─#text "(new"
│ ├─#text ")price"
			`,
		},
		{
			desc:  "only one character",
			input: `<b>wow!!!</b>next`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "wow!!"
│ ├─#text "!next"
			`,
		},
		{
			desc:  "symbol",
			input: `<b>10€</b>per month`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "10"
│ ├─#text "€per month"
			`,
		},
		{
			desc:  "multi-byte punctuation",
			input: `これは<b>「重要」</b>です`,
			expected: `
├─body
│ ├─#text "これは「"
│ ├─b
│ │ ├─#text "重要"
│ ├─#text "」です"
			`,
		},
		{
			desc:  "only punctuation",
			input: `out<b>.</b>after`,
			expected: `
├─body
│ ├─#text "out."
│ ├─b
│ ├─#text "after"
			`,
		},
		{
			desc:  "nested formatting",
			input: `<b>the <i>last.</i></b>word`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "the "
│ │ ├─i
│ │ │ ├─#text "last"
│ ├─#text ".word"
			`,
		},
		{
			desc:  "no text directly next to it",
			input: `<b>Note:</b><span>please</span>`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "Note"
│ ├─#text ":"
│ ├─span
│ │ ├─#text "please"
			`,
		},
		{
			desc:  "the word is outside of the parent",
			input: `<span><b>Note:</b></span>please`,
			expected: `
├─body
│ ├─span
│ │ ├─b
│ │ │ ├─#text "Note"
│ │ ├─#text ":"
│ ├─#text "please"
			`,
		},
		{
			desc:  "ignore comments",
			input: `<b>Note:<!--a--></b><!--b-->please`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "Note"
│ │ ├─#comment
│ ├─#text ":"
│ ├─#comment
│ ├─#text "please"
			`,
		},

		// - - - emoji - - - //
		{
			desc:  "emoji with multiple runes",
			input: `<b>hello 👍🏽</b>world`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "hello "
│ ├─#text "👍🏽world"
			`,
		},
		{
			desc:  "punctuation before emoji",
			input: `<b>hello!🎉</b>world`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "hello"
│ ├─#text "!🎉world"
			`,
		},
		{
			desc:  "long line of symbols",
			input: `<b>` + strings.Repeat("━", 8) + `</b>word`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "━━━"
│ ├─#text "━━━━━word"
			`,
		},

		// - - - not moved - - - //
		{
			desc:  "no punctuation",
			input: `before<b>middle</b>after`,
			expected: `
├─body
│ ├─#text "before"
│ ├─b
│ │ ├─#text "middle"
│ ├─#text "after"
			`,
		},
		{
			desc:  "next to whitespace",
			input: `the <b>(new)</b> price <b>one.</b> two`,
			expected: `
├─body
│ ├─#text "the "
│ ├─b
│ │ ├─#text "(new)"
│ ├─#text " price "
│ ├─b
│ │ ├─#text "one."
│ ├─#text "\u00a0two"
			`,
		},
		{
			desc:  "whitespace inside",
			input: `before<b> .middle. </b>after`,
			expected: `
├─body
│ ├─#text "before"
│ ├─b
│ │ ├─#text " .middle. "
│ ├─#text "after"
			`,
		},
		{
			desc:  "next to punctuation",
			input: `(<b>"new"</b>)`,
			expected: `
├─body
│ ├─#text "("
│ ├─b
│ │ ├─#text "\"new\""
│ ├─#text ")"
			`,
		},
		{
			desc:  "next to the end of the block",
			input: `<p><b>Note:</b></p><p>please</p>`,
			expected: `
├─body
│ ├─p
│ │ ├─b
│ │ │ ├─#text "Note:"
│ ├─p
│ │ ├─#text "please"
			`,
		},
		{
			desc:  "next to a line break",
			input: `<b>Note:</b><br/>please`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "Note:"
│ ├─br
│ ├─#text "please"
			`,
		},
		{
			desc:  "next to a link",
			input: `<b>Note:</b><a href="/">please</a>`,
			expected: `
├─body
│ ├─b
│ │ ├─#text "Note:"
│ ├─a (href="/")
│ │ ├─#text "please"
			`,
		},
		{
			desc:  "keep the punctuation inside the link",
			input: `<b><a href="/">Note:</a></b>please`,
			expected: `
├─body
│ ├─b
│ │ ├─a (href="/")
│ │ │ ├─#text "Note:"
│ ├─#text "please"
			`,
		},
		{
			desc:  "inside a code block",
			input: `<pre><b>Note:</b>please</pre>`,
			expected: `
├─body
│ ├─pre
│ │ ├─b
│ │ │ ├─#text "Note:"
│ │ ├─#text "please"
			`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			MovePunctuation(context.Background(), doc, func(n *html.Node) bool {
				name := dom.NodeName(n)
				return name == "b" || name == "i"
			})

			tester.ExpectRepresentation(t, doc, "output", run.expected)
		})
	}
}
