package converter_test

import (
	"sync"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
)

func TestTagType_Priority(t *testing.T) {
	t.Run("the TagType is used in the base RenderAsHTML", func(t *testing.T) {
		input := `<p>This <strong>bold</strong> and <i>italic</i> text</p>`

		conv := converter.NewConverter(
			converter.WithPlugins(
				base.NewBasePlugin(),
				commonmark.NewCommonmarkPlugin(), // <-- registered a renderer for <strong>
			),
		)

		{
			// - - html block - - //
			conv.Register.RendererFor("strong", converter.TagTypeBlock, base.RenderAsHTML, converter.PriorityStandard-10)
			output, err := conv.ConvertString(input)
			if err != nil {
				t.Fatal(err)
			}
			expected := "This\n\n<strong>bold</strong>\n\nand *italic* text"
			if output != expected {
				t.Errorf("expected %q but got %q", expected, output)
			}
		}
		{
			// - - html inline - - //
			conv.Register.RendererFor("strong", converter.TagTypeInline, base.RenderAsHTML, converter.PriorityStandard-20)
			output, err := conv.ConvertString(input)
			if err != nil {
				t.Fatal(err)
			}
			expected := "This <strong>bold</strong> and *italic* text"
			if output != expected {
				t.Errorf("expected %q but got %q", expected, output)
			}
		}
	})
	t.Run("the TagType can override the RenderHandler", func(t *testing.T) {
		conv := converter.NewConverter(
			converter.WithPlugins(
				base.NewBasePlugin(),
				commonmark.NewCommonmarkPlugin(), // <-- registered a renderer for <strong>
			),
		)
		conv.Register.TagType("strong", converter.TagTypeRemove, converter.PriorityStandard)

		// - - - //
		input := `<p>This <strong>bold</strong> and <i>italic</i> text</p>`
		expected := `This and *italic* text`

		output, err := conv.ConvertString(input)
		if err != nil {
			t.Fatal(err)
		}
		if output != expected {
			t.Errorf("expected %q but got %q", expected, output)
		}
	})
	t.Run("the RenderHandler can override the TagType", func(t *testing.T) {
		input := `
			<h1>heading</h1>

			<style>
			h1 { color: red; }
			</style>
		`

		conv := converter.NewConverter(
			converter.WithPlugins(
				base.NewBasePlugin(), // <-- registered the RemoveTagType for <style>
				commonmark.NewCommonmarkPlugin(),
			),
		)

		// - - - default - - - //
		output, err := conv.ConvertString(input)
		if err != nil {
			t.Fatal(err)
		}
		expected1 := "# heading"
		if output != expected1 {
			t.Errorf("expected %q but got %q", expected1, output)
		}

		// - - - overridden (with higher priority) - - - //
		conv.Register.RendererFor("style", converter.TagTypeBlock, base.RenderAsHTML, converter.PriorityEarly)

		output, err = conv.ConvertString(input)
		if err != nil {
			t.Fatal(err)
		}
		expected2 := "# heading\n\n<style>h1 { color: red; }</style>"
		if output != expected2 {
			t.Errorf("expected %q but got %q", expected2, output)
		}
	})
}

// One converter can be used from multiple goroutines.
// Note: This only fails with the race detector ("go test -race").
func TestTagType_Concurrent(t *testing.T) {
	// The timing is different every time, so one attempt is not enough.
	for range 100 {
		conv := converter.NewConverter(
			converter.WithPlugins(
				base.NewBasePlugin(),
				commonmark.NewCommonmarkPlugin(),
			),
		)
		// The base plugin already registered this with a later priority
		conv.Register.TagType("script", converter.TagTypeInline, converter.PriorityEarly)

		start := make(chan struct{})
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				<-start

				output, err := conv.ConvertString(`<p>before <script>content</script> after</p>`)
				if err != nil {
					t.Error(err)
				}
				if output != "before content after" {
					t.Errorf("got different output: %q", output)
				}
			})
		}
		close(start)
		wg.Wait()
	}
}
