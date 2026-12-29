package math

import (
	"errors"
	"strings"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/marker"
)

// placeholderByte is the character that the converter inserts _before_ every
// character that might need a backslash. See "converter/escape.go".
const placeholderByte byte = byte(marker.MarkerEscaping)

type option func(p *mathPlugin)

type delimiters struct {
	open  string
	close string
}

// WithInlineDelimiters changes the delimiters used for inline math.
//
// Other than the dollar sign, MathJax also supports "\(" and "\)" (e.g. `\(x\)`)
// when it is configured that way.
//
// default: "$" for the start and the end
func WithInlineDelimiters(open, close string) option {
	return func(p *mathPlugin) {
		p.inline = delimiters{open: open, close: close}
	}
}

// WithDisplayDelimiters changes the delimiters used for display math.
//
// Only the text content of the document is searched, so the delimiters have to
// be known beforehand. They can't be read from the MathJax configuration.
//
// default: "$$" for the start and the end
func WithDisplayDelimiters(open, close string) option {
	return func(p *mathPlugin) {
		p.display = delimiters{open: open, close: close}
	}
}

type mathPlugin struct {
	inline  delimiters
	display delimiters
}

// NewMathPlugin keeps math expressions intact and converts MathML back to
// markdown math. There are two cases that are handled:
//
//  1. Expressions that are already written as markdown syntax (e.g. `$\lambda$`)
//     would have their content escaped, which breaks the formula. The content
//     between the delimiters is _not_ escaped.
//
//  2. Elements like `<math><mi>λ</mi></math>` or the MathML that MathJax and
//     KaTeX generate would lose their meaning, since only the plain text is
//     converted. When the original TeX source is available (KaTeX & Wikipedia
//     use an `annotation` element, MathJax uses the `alttext` attribute) it is
//     written as markdown math. If there is no TeX source the original markup
//     is kept, because MathML can't be converted back to TeX.
//
// The plugin is _opt-in_ and never enabled by default: detecting math is a
// heuristic (e.g. "costs $5 and $10" must NOT become math) and disabling the
// escaping changes the output for everyone.
func NewMathPlugin(opts ...option) converter.Plugin {
	plugin := &mathPlugin{
		inline:  delimiters{open: "$", close: "$"},
		display: delimiters{open: "$$", close: "$$"},
	}
	for _, opt := range opts {
		opt(plugin)
	}

	return plugin
}

func (p *mathPlugin) Name() string {
	return "math"
}
func (p *mathPlugin) Init(conv *converter.Converter) error {
	if p.inline.open == "" || p.inline.close == "" {
		return errors.New("the inline math delimiters must not be empty")
	}
	if p.display.open == "" || p.display.close == "" {
		return errors.New("the display math delimiters must not be empty")
	}

	// The text is escaped by the "base" plugin (PriorityStandard) and
	// transformed by the "commonmark" plugin (PriorityLate). This handler needs
	// to run last, because only then all the placeholders are present that have
	// to be removed from inside the math expression.
	conv.Register.TextTransformer(p.handleTextTransform, converter.PriorityLate+100)

	conv.Register.PreRenderer(p.handlePreRender, converter.PriorityStandard)

	conv.Register.RendererFor("math", converter.TagTypeInline, p.renderMath, converter.PriorityStandard)

	return nil
}

// handleTextTransform removes the escaping placeholders from inside the math
// expressions, so that the content is written exactly as it was in the html.
func (p *mathPlugin) handleTextTransform(_ converter.Context, content string) string {
	// Only the first character of the delimiter is checked, because the
	// placeholders can be _between_ the characters of the delimiter (e.g. "\(\a(").
	if !strings.Contains(content, p.inline.open[:1]) && !strings.Contains(content, p.display.open[:1]) {
		return content
	}
	if !strings.Contains(content, string(placeholderByte)) {
		// Nothing is escaped (e.g. EscapeMode is "disabled"), so there is
		// nothing to do.
		return content
	}

	// Every escaped character has a placeholder _before_ it (e.g. "\a$"). The
	// placeholders would break the detection of the delimiters, so the text is
	// searched without them and the found positions are mapped back afterwards.
	positions := make([]int, 0, len(content))
	chars := make([]byte, 0, len(content))
	for index := 0; index < len(content); index++ {
		if content[index] == placeholderByte {
			continue
		}

		positions = append(positions, index)
		chars = append(chars, content[index])
	}

	remove := make([]bool, len(content))
	changed := false

	for index := 0; index < len(chars); {
		found, ok := p.findMath(chars, index)
		if !ok {
			index++
			continue
		}

		for charIndex := found.start; charIndex <= found.end; charIndex++ {
			placeholderIndex := positions[charIndex] - 1
			if placeholderIndex < 0 || content[placeholderIndex] != placeholderByte {
				continue
			}

			remove[placeholderIndex] = true
			changed = true
		}

		index = found.end + 1
	}

	if !changed {
		return content
	}

	var buf strings.Builder
	buf.Grow(len(content))
	for index := 0; index < len(content); index++ {
		if remove[index] {
			continue
		}
		buf.WriteByte(content[index])
	}

	return buf.String()
}

// rangeOfChars is a range of characters, both indexes are inclusive.
type rangeOfChars struct {
	start int
	end   int
}

// findMath checks if a math expression starts at the given index and returns
// the range of the whole expression (including the delimiters).
func (p *mathPlugin) findMath(chars []byte, index int) (rangeOfChars, bool) {
	if p.display != p.inline && hasPrefixAt(chars, index, p.display.open) {
		if found, ok := findDelimited(chars, index, p.display, false); ok {
			return found, true
		}
	}

	if hasPrefixAt(chars, index, p.inline.open) {
		return findDelimited(chars, index, p.inline, true)
	}

	return rangeOfChars{}, false
}

// findDelimited searches the closing delimiter for the opening delimiter at the
// given index.
//
//   - the content must not be empty
//   - the content must not contain a newline (for inline math)
//   - the opening delimiter must not be followed by a space (for "$")
//   - the closing delimiter must not be preceded by a space (for "$")
//   - the closing delimiter must not be followed by a digit (for "$")
//
// The space rules are only applied to the dollar sign, because it is also used
// for other things (e.g. "costs $5 and $10" must not be converted to math).
// Delimiters like "\(" are unambiguous.
func findDelimited(chars []byte, index int, delim delimiters, inline bool) (rangeOfChars, bool) {
	contentStart := index + len(delim.open)
	looksLikeMath := inline && strings.Contains(delim.open, "$")

	for position := contentStart; position+len(delim.close) <= len(chars); position++ {
		if !hasPrefixAt(chars, position, delim.close) {
			if inline && (chars[position] == '\n' || chars[position] == '\r') {
				return rangeOfChars{}, false
			}
			continue
		}
		if position == contentStart {
			// The content between both delimiters is empty.
			return rangeOfChars{}, false
		}

		if looksLikeMath {
			if isSpace(chars[contentStart]) || isSpace(chars[position-1]) {
				return rangeOfChars{}, false
			}

			contentEnd := position + len(delim.close)
			if contentEnd < len(chars) && isDigit(chars[contentEnd]) {
				return rangeOfChars{}, false
			}
		}

		return rangeOfChars{start: index, end: position + len(delim.close) - 1}, true
	}

	return rangeOfChars{}, false
}

// hasPrefixAt is like `bytes.HasPrefix(chars[index:], []byte(prefix))`, but
// without the allocations.
func hasPrefixAt(chars []byte, index int, prefix string) bool {
	if index+len(prefix) > len(chars) {
		return false
	}
	for offset := 0; offset < len(prefix); offset++ {
		if chars[index+offset] != prefix[offset] {
			return false
		}
	}

	return true
}

func isSpace(char byte) bool {
	switch char {
	case ' ', '\t', '\n', '\v', '\f', '\r':
		return true
	}
	return false
}

func isDigit(char byte) bool {
	return '0' <= char && char <= '9'
}
