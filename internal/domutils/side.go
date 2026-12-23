package domutils

import (
	"unicode/utf8"

	"github.com/rivo/uniseg"
	"golang.org/x/net/html"
)

// side is the start or the end of a node or text.
//
// Bold, italic, ... have a delimiter on both sides. With this
// we need the logic only once, instead of one version for each direction.
type side int

const (
	sideStart side = iota
	sideEnd
)

func (s side) opposite() side {
	if s == sideStart {
		return sideEnd
	}
	return sideStart
}

// siblingOn returns the sibling before the start or after the end of the node.
func siblingOn(node *html.Node, s side) *html.Node {
	if s == sideStart {
		return node.PrevSibling
	}
	return node.NextSibling
}

// childOn returns the first or the last child of the node.
func childOn(node *html.Node, s side) *html.Node {
	if s == sideStart {
		return node.FirstChild
	}
	return node.LastChild
}

// insertTextOn puts the text directly before the start or after the end of the node.
// The node needs to have a parent.
func insertTextOn(node *html.Node, s side, text string) {
	sibling := siblingOn(node, s)

	// Extend the existing text, so that there are never two text nodes next to each other.
	if sibling != nil && sibling.Type == html.TextNode {
		if s == sideStart {
			sibling.Data = sibling.Data + text
		} else {
			sibling.Data = text + sibling.Data
		}
		return
	}

	textNode := &html.Node{Type: html.TextNode, Data: text}
	if s == sideStart {
		node.Parent.InsertBefore(textNode, node)
	} else {
		node.Parent.InsertBefore(textNode, node.NextSibling)
	}
}

// runeOn returns the first or the last rune of the text.
func runeOn(text string, s side) rune {
	var r rune
	if s == sideStart {
		r, _ = utf8.DecodeRuneInString(text)
	} else {
		r, _ = utf8.DecodeLastRuneInString(text)
	}
	return r
}

// cutCharacterOn removes the first or the last character of the text.
//
// That is not the same as a rune, since for example
// an emoji can consist of multiple runes that belong together.
func cutCharacterOn(text string, s side) (character string, rest string) {
	if s == sideStart {
		character, rest, _, _ = uniseg.FirstGraphemeClusterInString(text, -1)
		return character, rest
	}

	// The characters can only be recognized from start to end
	remaining, state := text, -1
	for remaining != "" {
		character, remaining, _, state = uniseg.FirstGraphemeClusterInString(remaining, state)
	}
	return character, text[:len(text)-len(character)]
}
