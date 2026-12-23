package domutils

import (
	"context"

	"golang.org/x/net/html"
)

// A long line of symbols should stay inside of the formatting.
const maxMovedSymbols = 5

// MovePunctuation moves a punctuation character out of the formatting node
// if it would otherwise be between the delimiter and a word.
//
// For example "**Note:**please" is not recognized as bold, but "**Note**:please" is.
//
// It is enough to move one character, since a delimiter can be between two
// punctuation characters. Only for non-ASCII symbols (e.g. "!🎉") it can be more,
// since not every parser treats them as punctuation.
func MovePunctuation(ctx context.Context, doc *html.Node, isFormatting func(*html.Node) bool) {
	for _, node := range findOutsideCode(doc, isFormatting) {
		for _, s := range []side{sideStart, sideEnd} {
			for i := 0; i < maxMovedSymbols && movePunctuationOn(node, s); i++ {
			}
		}
	}
}

// movePunctuationOn moves one character and returns false if that was not needed.
func movePunctuationOn(node *html.Node, s side) bool {
	edge := findChildEdge(node, s, isNotTextOnly)
	if edge == nil || edge.Type != html.TextNode {
		return false
	}

	if !isPunctuationRune(runeOn(edge.Data, s)) || !touchesWord(node, s) {
		return false
	}

	character, rest := cutCharacterOn(edge.Data, s)
	insertTextOn(node, s, character)
	edge.Data = rest

	if edge.Data == "" {
		edge.Parent.RemoveChild(edge)
	}
	return true
}
