package textutils

import (
	"bytes"
	"slices"

	"github.com/JohannesKaufmann/html-to-markdown/v2/marker"
)

// IndentFollowingLines adds the indent to every line except for the first line,
// since the first line comes directly after the prefix (e.g. "- " or "[^1]: ").
//
// Empty lines are also indented. Otherwise GitHub would end a footnote
// at the empty line, if the footnote is inside of a blockquote or list.
func IndentFollowingLines(content []byte, indent []byte) []byte {
	content = bytes.ReplaceAll(content, []byte("\n"), append([]byte("\n"), indent...))

	// The newlines inside of code blocks are (temporarily) replaced with a marker
	codeBlockNewline := marker.BytesMarkerCodeBlockNewline
	return bytes.ReplaceAll(content, codeBlockNewline, append(slices.Clone(codeBlockNewline), indent...))
}
