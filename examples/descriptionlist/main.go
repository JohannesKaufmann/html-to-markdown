package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"golang.org/x/net/html"
)

func main() {
	input := "<p>Options</p><dl><dt>Cache</dt><dd>Store results.</dd></dl><p>See the guide.</p>"

	conv := converter.NewConverter(converter.WithPlugins(
		base.NewBasePlugin(),
		commonmark.NewCommonmarkPlugin(),
	))

	// CommonMark has no description list syntax. If your Markdown renderer
	// accepts raw HTML, keep the list as an HTML block.
	conv.Register.RendererFor("dl", converter.TagTypeBlock, keepHTML, converter.PriorityEarly)

	markdown, err := conv.ConvertString(input)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(markdown)
}

func keepHTML(_ converter.Context, w converter.Writer, node *html.Node) converter.RenderStatus {
	var block bytes.Buffer
	if err := html.Render(&block, node); err != nil {
		return converter.RenderTryNext
	}

	w.WriteString("\n\n")
	w.Write(block.Bytes())
	w.WriteString("\n\n")
	return converter.RenderSuccess
}
