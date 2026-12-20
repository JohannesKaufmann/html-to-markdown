package table

import (
	"fmt"
	"sync"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"golang.org/x/net/html"
)

type option func(p *tablePlugin) error

type SpanCellBehavior string

const (
	// SpanBehaviorEmpty renders an empty cell.
	SpanBehaviorEmpty SpanCellBehavior = "empty"
	// SpanBehaviorMirror renders the same content as the original cell.
	SpanBehaviorMirror SpanCellBehavior = "mirror"
)

// WithSpanCellBehavior configures how cells affected by colspan/rowspan attributes
// should be rendered. When a cell spans multiple columns or rows, the affected cells
// can either be empty or contain the same content as the original cell.
func WithSpanCellBehavior(behavior SpanCellBehavior) option {
	return func(p *tablePlugin) error {
		switch behavior {
		case "":
			// TODO: should we allow empty string?
			return nil

		case SpanBehaviorEmpty, SpanBehaviorMirror:
			p.spanCellBehavior = behavior
			return nil

		default:
			return fmt.Errorf("unknown value %q for span cell behavior", behavior)
		}
	}
}

type NewlineBehavior string

const (
	// NewlineBehaviorSkip skips tables with newlines in cells (default).
	NewlineBehaviorSkip NewlineBehavior = "skip"
	// NewlineBehaviorPreserve preserves newlines in cells as html "<br />" tags.
	NewlineBehaviorPreserve NewlineBehavior = "preserve"
	// NewlineBehaviorHTML is like NewlineBehaviorPreserve, but block content
	// (e.g. lists or code blocks) in cells is written as html tags.
	NewlineBehaviorHTML NewlineBehavior = "html"
)

// WithNewlineBehavior configures how to handle newlines in table cells.
// When set to NewlineBehaviorSkip (default), tables with newlines in cells are skipped.
// When set to NewlineBehaviorPreserve, newlines are preserved in cells as html "<br />" tags
// (e.g. "first<br />second" for a line break and "first<br /><br />second" between paragraphs).
//
// Markdown tables don't support multiline content by default, so this provides a workaround to still convert tables with newlines.
//
// Note: Some content cannot be inside a markdown table cell, even with NewlineBehaviorPreserve.
// Tables containing lists, blockquotes, code blocks, headings, horizontal rules or nested tables are still skipped.
//
// When set to NewlineBehaviorHTML, newlines are also preserved as "<br />" tags. Additionally that content
// is written as html tags, with markdown inside (e.g. "<ul><li>**bold** [link](/a)</li></ul>"), so the table is not skipped.
func WithNewlineBehavior(behavior NewlineBehavior) option {
	return func(p *tablePlugin) error {
		switch behavior {
		case "":
			// Allow empty string to default to Skip
			return nil

		case NewlineBehaviorSkip, NewlineBehaviorPreserve, NewlineBehaviorHTML:
			p.newlineBehavior = behavior
			return nil

		default:
			return fmt.Errorf("unknown value %q for newline behavior", behavior)
		}
	}
}

type CellPaddingBehavior string

const (
	// CellPaddingBehaviorAligned adds visual padding to cells to make each column equal width (default).
	CellPaddingBehaviorAligned CellPaddingBehavior = "aligned"
	// CellPaddingBehaviorMinimal keeps a very small amount of padding to balance table readability while also reducing character count.
	CellPaddingBehaviorMinimal CellPaddingBehavior = "minimal"
	// CellPaddingBehaviorNone refrains from adding the padding to the cells.
	CellPaddingBehaviorNone CellPaddingBehavior = "none"
)

// WithCellPaddingBehavior configures how to handle padding in table cells.
// When set to "aligned" (default), every cell's text is padded to the width of the largest cell in its column.
// When set to "minimal", every cell gets a space at the beginning and end of the cell for some minimal padding.
// When set to "none", no extra padding is applied to cells.
func WithCellPaddingBehavior(behavior CellPaddingBehavior) option {
	return func(p *tablePlugin) error {
		switch behavior {
		case "":
			// Allow empty string to default to "aligned"
			p.cellPaddingBehavior = CellPaddingBehaviorAligned
			return nil

		case CellPaddingBehaviorAligned, CellPaddingBehaviorMinimal, CellPaddingBehaviorNone:
			p.cellPaddingBehavior = behavior
			return nil

		default:
			return fmt.Errorf("unknown value %q for cell padding behavior", behavior)
		}
	}
}

// WithSkipEmptyRows configures the table plugin to omit empty rows from the output.
// An empty row is defined as a row where all cells contain no content or only whitespace.
// When set to true, empty rows will be omitted from the output. When false (default),
// all rows are preserved.
func WithSkipEmptyRows(skip bool) option {
	return func(p *tablePlugin) error {
		p.skipEmptyRows = skip
		return nil
	}
}

// WithHeaderPromotion configures whether the first row should be treated as a header
// when the table has no explicit header row (e.g. <th> elements). When set to true, the
// first row will be converted to a header row with separator dashes. When false (default),
// all rows are treated as regular content.
func WithHeaderPromotion(promote bool) option {
	return func(p *tablePlugin) error {
		p.promoteFirstRowToHeader = promote
		return nil
	}
}

// WithPresentationTables configures whether tables marked with role="presentation"
// should be converted to markdown. When set to true, presentation tables will be
// converted like regular tables. When false (default), these tables are skipped
// since they typically represent layout rather than semantic content.
func WithPresentationTables(convert bool) option {
	return func(p *tablePlugin) error {
		p.convertPresentationTables = convert
		return nil
	}
}

type tablePlugin struct {
	m   sync.RWMutex
	err error

	spanCellBehavior          SpanCellBehavior
	newlineBehavior           NewlineBehavior
	skipEmptyRows             bool
	promoteFirstRowToHeader   bool
	convertPresentationTables bool
	cellPaddingBehavior       CellPaddingBehavior
}

func (p *tablePlugin) setError(err error) {
	p.m.Lock()
	defer p.m.Unlock()

	p.err = err
}
func (p *tablePlugin) getError() error {
	p.m.RLock()
	defer p.m.RUnlock()

	return p.err
}

func NewTablePlugin(opts ...option) converter.Plugin {
	plugin := &tablePlugin{
		cellPaddingBehavior: CellPaddingBehaviorAligned,
	}
	for _, opt := range opts {
		err := opt(plugin)
		if err != nil {
			plugin.setError(err)
			break
		}
	}
	return plugin
}

func (s *tablePlugin) Name() string {
	return "table"
}

func (s *tablePlugin) Init(conv *converter.Converter) error {
	if err := s.getError(); err != nil {
		// Any error raised from the option func
		return err
	}

	conv.Register.EscapedChar('|')

	conv.Register.Renderer(s.handleRender, converter.PriorityStandard)
	if s.newlineBehavior == NewlineBehaviorHTML {
		conv.Register.Renderer(s.handleRenderBlockInCell, converter.PriorityEarly)
	}

	return nil
}

func (s *tablePlugin) handleRender(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	name := dom.NodeName(n)
	switch name {
	case "table":
		return s.renderTable(ctx, w, n)

	case "tr":
		// Normally, when the "table" gets rendered we do NOT go into this case.
		// But as a fallback we separate the rows through newlines.
		return s.renderFallbackRow(ctx, w, n)

	}

	return converter.RenderTryNext
}

func (s *tablePlugin) renderFallbackRow(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
	w.WriteString("\n\n")
	ctx.RenderChildNodes(ctx, w, n)
	w.WriteString("\n\n")
	return converter.RenderSuccess
}
