package math_test

import (
	"bytes"
	"testing"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	mathplugin "github.com/JohannesKaufmann/html-to-markdown/v2/plugin/math"
)

func TestNewMathPlugin(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:     "inline math",
			input:    `<p>some formula: $\lambda$</p>`,
			expected: `some formula: $\lambda$`,
		},
		{
			desc:     "inline math with subscript",
			input:    `<p>$\lambda_{max}$</p>`,
			expected: `$\lambda_{max}$`,
		},
		{
			desc:     "inline math with asterisk",
			input:    `<p>$a*b$</p>`,
			expected: `$a*b$`,
		},
		{
			desc:     "inline math with angle bracket",
			input:    `<p>$a < b$</p>`,
			expected: `$a < b$`,
		},
		{
			desc:     "display math",
			input:    `<p>$$ \frac{a}{b} $$</p>`,
			expected: `$$ \frac{a}{b} $$`,
		},
		{
			desc:     "two inline expressions",
			input:    `<p>$x$ and $y$</p>`,
			expected: `$x$ and $y$`,
		},
		{
			desc:     "display and inline expression",
			input:    `<p>$$x$$ and $y$</p>`,
			expected: `$$x$$ and $y$`,
		},
		{
			desc:     "inline math inside a heading",
			input:    `<h1>$\lambda_{max}$</h1>`,
			expected: `# $\lambda_{max}$`,
		},
		{
			desc:     "inline math inside a link",
			input:    `<p><a href="/x">$\lambda_{max}$</a></p>`,
			expected: `[$\lambda_{max}$](/x)`,
		},
		{
			desc:     "currency is not math",
			input:    `<p>costs $5 and $10</p>`,
			expected: `costs $5 and $10`,
		},
		{
			desc:     "unmatched dollar is not math",
			input:    `<p>unmatched $dollar</p>`,
			expected: `unmatched $dollar`,
		},
		{
			desc:     "markdown outside of math is still escaped",
			input:    `<p>$\lambda$ and *fake*</p>`,
			expected: `$\lambda$ and \*fake*`,
		},
		{
			desc:     "math next to a link",
			input:    `<p>$\lambda$ <a href="/x">link</a></p>`,
			expected: `$\lambda$ [link](/x)`,
		},

		// - - - MathML - - - //

		{
			desc:     "mathml with tex annotation",
			input:    `<p>some formula: <math><semantics><mrow><mi>λ</mi></mrow><annotation encoding="application/x-tex">\lambda</annotation></semantics></math></p>`,
			expected: `some formula: $\lambda$`,
		},
		{
			desc:     "mathml with alttext",
			input:    `<p><math alttext="\lambda"><mi>λ</mi></math></p>`,
			expected: `$\lambda$`,
		},
		{
			desc:     "mathml display block",
			input:    `<math display="block"><semantics><mrow><mi>x</mi></mrow><annotation encoding="application/x-tex">x^2</annotation></semantics></math>`,
			expected: "$$\nx^2\n$$",
		},
		{
			desc:     "mathml without tex source keeps the markup",
			input:    `<p><math><msup><mi>x</mi><mn>2</mn></msup></math></p>`,
			expected: `<math><msup><mi>x</mi><mn>2</mn></msup></math>`,
		},
		{
			desc:     "mathml in mixed content",
			input:    `<p><math><mi>λ</mi></math> and *fake*</p>`,
			expected: `<math><mi>λ</mi></math> and \*fake*`,
		},
		{
			desc:     "katex duplicate is removed",
			input:    `<p>Formula: <span class="katex"><span class="katex-mathml"><math><semantics><mrow><mi>λ</mi></mrow><annotation encoding="application/x-tex">\lambda</annotation></semantics></math></span><span class="katex-html" aria-hidden="true">λ</span></span> end.</p>`,
			expected: `Formula: $\lambda$ end.`,
		},
		{
			desc:     "mathjax visual rendering is removed",
			input:    `<p>Formula: <mjx-container class="MathJax"><mjx-math><mjx-mi>λ</mjx-mi></mjx-math><mjx-assistive-mml display="inline"><math><mi>λ</mi></math></mjx-assistive-mml></mjx-container> end.</p>`,
			expected: `Formula: <math><mi>λ</mi></math> end.`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					mathplugin.NewMathPlugin(),
				),
			)

			out, err := conv.ConvertString(run.input)
			if err != nil {
				t.Fatal(err)
			}
			if out != run.expected {
				t.Errorf("expected %q but got %q", run.expected, out)
			}
		})
	}
}

func TestWithDelimiters(t *testing.T) {
	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			mathplugin.NewMathPlugin(
				mathplugin.WithInlineDelimiters(`\(`, `\)`),
				mathplugin.WithDisplayDelimiters(`\[`, `\]`),
			),
		),
	)

	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:     "inline",
			input:    `<p>\(x^2\)</p>`,
			expected: `\(x^2\)`,
		},
		{
			desc:     "inline with spaces",
			input:    `<p>\( a_{1} \)</p>`,
			expected: `\( a_{1} \)`,
		},
		{
			desc:     "display",
			input:    `<p>\[\frac{a}{b}\]</p>`,
			expected: `\[\frac{a}{b}\]`,
		},
		{
			desc:     "dollar sign is no math anymore",
			input:    `<p>$a_{1}$</p>`,
			expected: `$a\_{1}$`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			out, err := conv.ConvertString(run.input)
			if err != nil {
				t.Fatal(err)
			}
			if out != run.expected {
				t.Errorf("expected %q but got %q", run.expected, out)
			}
		})
	}
}

func TestEscapeModeDisabled(t *testing.T) {
	conv := converter.NewConverter(
		converter.WithEscapeMode(converter.EscapeModeDisabled),
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			mathplugin.NewMathPlugin(),
		),
	)

	input := `<p>$\lambda_{max}$</p>`
	expected := `$\lambda_{max}$`

	out, err := conv.ConvertString(input)
	if err != nil {
		t.Fatal(err)
	}
	if out != expected {
		t.Errorf("expected %q but got %q", expected, out)
	}
}

func TestEmptyDelimiters(t *testing.T) {
	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			mathplugin.NewMathPlugin(
				mathplugin.WithInlineDelimiters("", ""),
			),
		),
	)

	if _, err := conv.ConvertString(`<p>text</p>`); err == nil {
		t.Error("expected an error for empty delimiters, but got none")
	}
}

func TestGoldenFiles(t *testing.T) {
	goldenFileConvert := func(htmlInput []byte) ([]byte, error) {
		conv := converter.NewConverter(
			converter.WithPlugins(
				base.NewBasePlugin(),
				commonmark.NewCommonmarkPlugin(),
				mathplugin.NewMathPlugin(),
			),
		)

		return conv.ConvertReader(bytes.NewReader(htmlInput))
	}

	tester.GoldenFiles(t, goldenFileConvert, goldenFileConvert)
}
