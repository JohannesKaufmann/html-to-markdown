package footnote

import (
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/escape"
)

// There are no options yet. Accepting them already means
// that they can be added without changing the signature.
type option func(p *footnotePlugin)

type footnotePlugin struct{}

// NewFootnotePlugin converts html footnotes to markdown footnotes:
//
//	Pizza was invented in Naples[^1].
//
//	[^1]: Probably around 1700.
//
// A footnote is a <sup> link to a list item (the note) that also links back.
// If one of the list items is not a footnote, the whole list stays a normal list.
// The same applies to notes inside a table, since that is not possible with markdown.
//
// The labels are numbered in the order in which the notes are first referenced.
func NewFootnotePlugin(opts ...option) converter.Plugin {
	plugin := &footnotePlugin{}
	for _, opt := range opts {
		opt(plugin)
	}
	return plugin
}

func (p *footnotePlugin) Name() string {
	return "footnote"
}

func (p *footnotePlugin) Init(conv *converter.Converter) error {
	// Note: This needs to run after all the other functions. We remember the nodes,
	// but the other functions are still swapping & removing nodes.
	conv.Register.PreRenderer(p.handlePreRender, converter.PriorityLate+200)

	conv.Register.EscapedChar('(', ':')
	conv.Register.UnEscaper(escape.IsAfterFootnoteReference, converter.PriorityStandard)

	// Note: This needs to run before the links & lists are rendered.
	conv.Register.Renderer(p.handleRender, converter.PriorityEarly)

	return nil
}
