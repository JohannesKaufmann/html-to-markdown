package commonmark_test

import (
	"bytes"
	"testing"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
)

func TestGoldenFiles(t *testing.T) {
	goldenFileConvert := func(htmlInput []byte) ([]byte, error) {
		conv := converter.NewConverter(
			converter.WithPlugins(
				base.NewBasePlugin(),
				commonmark.NewCommonmarkPlugin(),
			),
		)

		// It makes the testcases easier to read if we keep the <!-- comment --> as raw html block.
		// To override the setting from the base it needs to run *early*
		conv.Register.RendererFor("#comment", converter.TagTypeBlock, base.RenderAsHTML, converter.PriorityEarly)

		return conv.ConvertReader(bytes.NewReader(htmlInput))
	}
	roundTripConvert := func(html []byte) (markdown []byte, err error) {
		// For the golden files we are keeping #comment as a block
		// but collapse treats it as an inline element (which it is).
		//
		// So this testcase would cause problems.
		// "<div>before    <!-- -->    after</div>"

		md, err := htmltomarkdown.ConvertString(string(html))

		return []byte(md), err
	}

	tester.GoldenFiles(t, goldenFileConvert, roundTripConvert)
}

// The other golden files use the default options. There should only be a separate
// folder if an option affects the whole document. Otherwise use TestOptionFunc.
func TestGoldenFiles_LinkStyleReferencedIndex(t *testing.T) {
	goldenFileConvert := func(htmlInput []byte) ([]byte, error) {
		conv := converter.NewConverter(
			converter.WithPlugins(
				base.NewBasePlugin(),
				commonmark.NewCommonmarkPlugin(
					commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
				),
			),
		)

		return conv.ConvertReader(bytes.NewReader(htmlInput))
	}

	tester.GoldenFiles(t, goldenFileConvert, goldenFileConvert)
}

func TestOptionFunc(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		options  []commonmark.OptionFunc
		expected string
	}{
		// - - - - - - - - - - Italic & Bold - - - - - - - - - - //
		{
			desc: "WithEmDelimiter",
			options: []commonmark.OptionFunc{
				commonmark.WithEmDelimiter("_"),
			},
			input:    `<em>italic</em>`,
			expected: `_italic_`,
		},
		{
			// "__bold___italic_" would not be recognized
			desc: "WithEmDelimiter and WithStrongDelimiter next to each other",
			options: []commonmark.OptionFunc{
				commonmark.WithEmDelimiter("_"),
				commonmark.WithStrongDelimiter("__"),
			},
			input:    `<p><strong>bold</strong><em>italic</em></p>`,
			expected: `**bold***italic*`,
		},
		{
			desc: "WithEmDelimiter and WithStrongDelimiter inside a word",
			options: []commonmark.OptionFunc{
				commonmark.WithEmDelimiter("_"),
				commonmark.WithStrongDelimiter("__"),
			},
			input:    `<p>un<em>believ</em>able, price<strong>s</strong>, a <em>normal</em> <strong>word</strong>.</p>`,
			expected: `un*believ*able, price**s**, a _normal_ __word__.`,
		},
		{
			desc: "WithEmDelimiter inside of strong that touches a word",
			options: []commonmark.OptionFunc{
				commonmark.WithEmDelimiter("_"),
			},
			input:    `<p>the<strong><em>last</em></strong>word</p>`,
			expected: `the***last***word`,
		},
		{
			desc: "WithEmDelimiter next to the default strong delimiter",
			options: []commonmark.OptionFunc{
				commonmark.WithEmDelimiter("_"),
			},
			input:    `<p><strong>bold</strong><em>italic</em></p>`,
			expected: `**bold***italic*`,
		},
		{
			desc: "WithStrongDelimiter",
			options: []commonmark.OptionFunc{
				commonmark.WithStrongDelimiter("__"),
			},
			input:    `<b>bold</b>`,
			expected: `__bold__`,
		},

		// - - - - - - - - - - Horizontal Rule - - - - - - - - - - //
		{
			desc: "WithHorizontalRule(***)",
			options: []commonmark.OptionFunc{
				commonmark.WithHorizontalRule("***"),
			},
			input:    `<hr />`,
			expected: `***`,
		},
		{
			desc: "WithHorizontalRule(******)",
			options: []commonmark.OptionFunc{
				commonmark.WithHorizontalRule("******"),
			},
			input:    `<hr />`,
			expected: `******`,
		},
		{
			desc: "WithHorizontalRule(---)",
			options: []commonmark.OptionFunc{
				commonmark.WithHorizontalRule("---"),
			},
			input:    `<hr />`,
			expected: `---`,
		},
		{
			desc: "WithHorizontalRule(___)",
			options: []commonmark.OptionFunc{
				commonmark.WithHorizontalRule("___"),
			},
			input:    `<hr />`,
			expected: `___`,
		},

		// - - - - - - - - - - List - - - - - - - - - - //
		{
			desc: "WithBulletListMarker(+)",
			options: []commonmark.OptionFunc{
				commonmark.WithBulletListMarker("+"),
			},
			input:    `<ul><li>list item</li></ul>`,
			expected: `+ list item`,
		},
		{
			desc: "WithBulletListMarker(*)",
			options: []commonmark.OptionFunc{
				commonmark.WithBulletListMarker("*"),
			},
			input:    `<ul><li>list a</li></ul>  <ul><li>list b</li></ul>`,
			expected: "* list a\n\n<!--THE END-->\n\n* list b",
		},
		{
			desc: "WithBulletListMarker(*) and WithListEndComment(false)",
			options: []commonmark.OptionFunc{
				commonmark.WithBulletListMarker("*"),
				commonmark.WithListEndComment(false),
			},
			input:    `<ul><li>list a</li></ul>  <ul><li>list b</li></ul>`,
			expected: "* list a\n\n* list b",
		},

		// - - - - - - - - - - Code - - - - - - - - - - //
		{
			desc: "WithCodeBlockFence",
			options: []commonmark.OptionFunc{
				commonmark.WithCodeBlockFence("~~~"),
			},
			input:    `<pre><code>hello world</code></pre>`,
			expected: "~~~\nhello world\n~~~",
		},

		// - - - - - - - - - - Heading - - - - - - - - - - //
		{
			desc: "WithHeadingStyle(atx)",
			options: []commonmark.OptionFunc{
				commonmark.WithHeadingStyle("atx"),
			},
			input:    `<h1>important<br/>heading</h1>`,
			expected: "# important heading",
		},
		{
			desc: "WithHeadingStyle(setext)",
			options: []commonmark.OptionFunc{
				commonmark.WithHeadingStyle("setext"),
			},
			input:    `<h1>important<br/>heading</h1>`,
			expected: "important  \nheading\n===========",
		},
		{
			desc: "WithHeadingStyle(setext) h1 with block child",
			options: []commonmark.OptionFunc{
				commonmark.WithHeadingStyle("setext"),
			},
			input:    `<h1><p>Hello</p></h1>`,
			expected: "Hello\n=====",
		},
		{
			desc: "WithHeadingStyle(setext) h2 with block child",
			options: []commonmark.OptionFunc{
				commonmark.WithHeadingStyle("setext"),
			},
			input:    `<h2><p>Hello</p></h2>`,
			expected: "Hello\n-----",
		},
		{
			desc: "WithHeadingStyle(setext) with surrounding breaks",
			options: []commonmark.OptionFunc{
				commonmark.WithHeadingStyle("setext"),
			},
			input:    `<h2><br /><br />heading with breaks<br /><br /></h2>`,
			expected: "heading with breaks\n-------------------",
		},
		{
			desc: "WithHeadingStyle(setext) with multiple paragraphs",
			options: []commonmark.OptionFunc{
				commonmark.WithHeadingStyle("setext"),
			},
			input:    `<h1><p>Hello</p><p>World</p></h1>`,
			expected: "Hello  \n\\\nWorld\n=======",
		},

		// - - - - - - - - - - Link - - - - - - - - - - //
		{
			desc: "WithLinkEmptyHrefBehavior(render)",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkEmptyHrefBehavior("render"),
			},
			input:    `<a href="">the link content</a>`,
			expected: "[the link content]()",
		},
		{
			desc: "WithLinkEmptyHrefBehavior(skip)",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkEmptyHrefBehavior("skip"),
			},
			input:    `<a href="">the link content</a>`,
			expected: "the link content",
		},
		// - - - //
		{
			desc: "WithLinkEmptyContentBehavior(render)",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkEmptyContentBehavior("render"),
			},
			input:    `<a href="/page"></a>`,
			expected: "[](/page)",
		},
		{
			desc: "WithLinkEmptyContentBehavior(skip)",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkEmptyContentBehavior("skip"),
			},
			input:    `<a href="/page"></a>`,
			expected: "",
		},

		// - - - //
		{
			desc: "WithLinkStyle(inlined)",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleInlined),
			},
			input:    `<a href="/about">link</a>`,
			expected: "[link](/about)",
		},
		{
			desc: "WithLinkStyle(referenced_index)",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			},
			input:    `<p>Read the <a href="/dough">dough guide</a> or the <a href="/sauce">sauce guide</a>.</p><p>The end.</p>`,
			expected: "Read the [dough guide][1] or the [sauce guide][2].\n\nThe end.\n\n[1]: /dough\n[2]: /sauce",
		},
		{
			desc: "WithLinkStyle(referenced_index) same link",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			},
			input:    `<p><a href="/dough">dough guide</a>, <a href="/sauce">sauce guide</a> and <a href="/dough">the dough</a></p>`,
			expected: "[dough guide][1], [sauce guide][2] and [the dough][1]\n\n[1]: /dough\n[2]: /sauce",
		},
		{
			desc: "WithLinkStyle(referenced_index) same link with another title",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			},
			input:    `<p><a href="/dough">A</a> <a href="/dough" title="The &quot;best&quot; dough">B</a></p>`,
			expected: "[A][1] [B][2]\n\n[1]: /dough\n[2]: /dough 'The \"best\" dough'",
		},
		{
			desc: "WithLinkStyle(referenced_index) without href",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			},
			input:    `<p><a href="">A</a> <a href="/dough">B</a></p>`,
			expected: "[A]() [B][1]\n\n[1]: /dough",
		},
		{
			desc: "WithLinkStyle(referenced_index) without content",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			},
			input:    `<p><a href="/dough"></a></p>`,
			expected: "[][1]\n\n[1]: /dough",
		},
		{
			desc: "WithLinkStyle(referenced_index) image",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			},
			input:    `<p><a href="/dough"><img src="/dough.png" alt="dough" /></a></p>`,
			expected: "[![dough](/dough.png)][1]\n\n[1]: /dough",
		},
		{
			desc: "WithLinkStyle(referenced_index) after a list",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			},
			input:    `<blockquote><ul><li><a href="/dough">A</a></li></ul></blockquote>`,
			expected: "> - [A][1]\n\n[1]: /dough",
		},
		{
			desc: "WithLinkStyle(referenced_index) text that looks like a definition",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			},
			input:    `<p>[1]: /text</p><p>[A][1] <a href="/dough">B</a>[1]</p>`,
			expected: "\\[1]: /text\n\n\\[A]\\[1] [B][1]\\[1]\n\n[1]: /dough",
		},
		{
			desc: "WithLinkStyle(referenced_index) empty paragraph at the end",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			},
			input:    `<p><a href="/dough">A</a></p><p>&nbsp;</p>`,
			expected: "[A][1]\n\n[1]: /dough",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(
						tC.options...,
					),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			if output != tC.expected {
				t.Errorf("expected %q but got %q", tC.expected, output)
			}
		})
	}
}

func TestHeading_EscapeModeDisabled(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:     "pound sign directly after a character",
			input:    `<h2>Learn C#</h2>`,
			expected: `## Learn C#`,
		},
		{
			desc:     "pound sign after a space",
			input:    `<h2>Heading #</h2>`,
			expected: `## Heading \#`,
		},
		{
			desc:     "multiple pound signs after a space",
			input:    `<h2>Heading ##</h2>`,
			expected: `## Heading #\#`,
		},
		{
			desc:     "only a pound sign",
			input:    `<h2>#</h2>`,
			expected: `## \#`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithEscapeMode(converter.EscapeModeDisabled),
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			if output != tC.expected {
				t.Errorf("expected %q but got %q", tC.expected, output)
			}
		})
	}
}

func TestOptionFunc_ValidationError(t *testing.T) {
	testCases := []struct {
		desc          string
		options       []commonmark.OptionFunc
		expectedError string
	}{
		{
			desc: "WithEmDelimiter(__)",
			options: []commonmark.OptionFunc{
				commonmark.WithEmDelimiter("__"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for EmDelimiter:"__" must be exactly 1 character of "*" or "_"`,
		},
		{
			desc: "WithEmDelimiter(**)",
			options: []commonmark.OptionFunc{
				commonmark.WithEmDelimiter("**"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for EmDelimiter:"**" must be exactly 1 character of "*" or "_"`,
		},

		{
			desc: "WithStrongDelimiter(_)",
			options: []commonmark.OptionFunc{
				commonmark.WithStrongDelimiter("_"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for StrongDelimiter:"_" must be exactly 2 characters of "**" or "__"`,
		},
		{
			desc: "WithStrongDelimiter(*)",
			options: []commonmark.OptionFunc{
				commonmark.WithStrongDelimiter("*"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for StrongDelimiter:"*" must be exactly 2 characters of "**" or "__"`,
		},

		{
			desc: "WithHorizontalRule(* *)",
			options: []commonmark.OptionFunc{
				commonmark.WithHorizontalRule("* *"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for HorizontalRule:"* *" must be at least 3 characters of "*", "_" or "-"`,
		},
		{
			desc: "WithHorizontalRule(+++)",
			options: []commonmark.OptionFunc{
				commonmark.WithHorizontalRule("+++"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for HorizontalRule:"+++" must be at least 3 characters of "*", "_" or "-"`,
		},

		{
			desc: "WithBulletListMarker(_)",
			options: []commonmark.OptionFunc{
				commonmark.WithBulletListMarker("_"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for BulletListMarker:"_" must be one of "-", "+" or "*"`,
		},

		{
			desc: "WithCodeBlockFence(~~)",
			options: []commonmark.OptionFunc{
				commonmark.WithCodeBlockFence("~~"),
			},
			expectedError: "error while initializing \"commonmark\" plugin: invalid value for CodeBlockFence:\"~~\" must be one of \"```\" or \"~~~\"",
		},

		{
			desc: "WithHeadingStyle(ATX)",
			options: []commonmark.OptionFunc{
				commonmark.WithHeadingStyle("ATX"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for HeadingStyle:"ATX" must be one of "atx" or "setext"`,
		},
		{
			desc: "WithHeadingStyle(misspelling settext)",
			options: []commonmark.OptionFunc{
				commonmark.WithHeadingStyle("settext"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for HeadingStyle:"settext" must be one of "atx" or "setext"`,
		},

		{
			desc: "WithLinkStyle(misspelling reference_index)",
			options: []commonmark.OptionFunc{
				commonmark.WithLinkStyle("reference_index"),
			},
			expectedError: `error while initializing "commonmark" plugin: invalid value for LinkStyle:"reference_index" must be one of "inlined" or "referenced_index"`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(
						tC.options...,
					),
				),
			)

			_, err := conv.ConvertString("<strong>bold text</strong>")
			if err == nil {
				t.Fatal("expected an error but got nil")
			}

			_, isValidateConfigError := err.(*commonmark.ValidateConfigError)
			if !isValidateConfigError {
				// t.Error("the error is not of type ValidateConfigError")
			}

			actual := err.Error()
			if actual != tC.expectedError {
				t.Errorf("expected %q but got %q", tC.expectedError, actual)
			}
		})
	}
}
