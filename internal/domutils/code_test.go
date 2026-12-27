package domutils

import (
	"strings"
	"testing"

	"github.com/JohannesKaufmann/dom"
	"golang.org/x/net/html"
)

func parseFirstPre(t *testing.T, input string) *html.Node {
	t.Helper()

	doc, err := html.Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	pre := dom.FindFirstNode(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == "pre"
	})
	if pre == nil {
		t.Fatal("no pre found")
	}
	return pre
}

// The expected values are the lines that the browser shows for the pre tag
// (checked visually in Chrome). Exceptions are marked with "differs from the browser".
func TestCollectCodeText(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		expected string
	}{
		// - - - text - - - //
		{
			desc:     "empty",
			input:    `<pre></pre>`,
			expected: "",
		},
		{
			desc:     "newlines are kept",
			input:    "<pre>a\nb</pre>",
			expected: "a\nb",
		},
		{
			desc:     "spaces and tabs are kept",
			input:    "<pre>  a\t b  </pre>",
			expected: "  a\t b  ",
		},
		{
			desc:     "entities are decoded",
			input:    `<pre>&lt;a&gt; &amp; b</pre>`,
			expected: "<a> & b",
		},
		{
			desc:     "the newline directly after pre is removed by the html parser",
			input:    "<pre>\na</pre>",
			expected: "a",
		},
		{
			desc:     "the newline directly after code is kept",
			input:    "<pre><code>\na</code></pre>",
			expected: "\na",
		},
		{
			desc:     "trailing newlines are kept",
			input:    "<pre>a\n\n</pre>",
			expected: "a\n\n",
		},
		{
			desc:     "inline tags are removed",
			input:    `<pre><span class="kw">if</span> <b>a</b></pre>`,
			expected: "if a",
		},
		{
			desc:     "adjacent spans stay on the same line",
			input:    `<pre><span>a</span><span>b</span></pre>`,
			expected: "ab",
		},
		{
			desc:     "comments are removed",
			input:    `<pre>a<!-- c -->b</pre>`,
			expected: "ab",
		},
		{
			desc:     "style and script are removed",
			input:    `<pre>a<style>x{}</style><script>1</script>b</pre>`,
			expected: "ab",
		},

		// - - - br - - - //
		{
			desc:     "br",
			input:    `<pre>a<br>b</pre>`,
			expected: "a\nb",
		},
		{
			desc:     "two br",
			input:    `<pre>a<br><br>b</pre>`,
			expected: "a\n\nb",
		},
		{
			desc:     "br at the start",
			input:    `<pre><br>a</pre>`,
			expected: "\na",
		},
		{
			desc:     "br at the end",
			input:    `<pre>a<br></pre>`,
			expected: "a\n",
		},

		// - - - blocks - - - //
		{
			desc:     "one div per line",
			input:    `<pre><div>a</div><div>b</div></pre>`,
			expected: "a\nb",
		},
		{
			desc:     "text before and after a div",
			input:    `<pre>a<div>b</div>c</pre>`,
			expected: "a\nb\nc",
		},
		{
			desc:     "nested divs",
			input:    `<pre><div><div>a</div></div><div>b</div></pre>`,
			expected: "a\nb",
		},
		{
			desc:     "empty div",
			input:    `<pre>a<div></div>b</pre>`,
			expected: "a\nb",
		},
		{
			desc:     "div with only a br is an empty line",
			input:    `<pre><div>a</div><div><br></div><div>b</div></pre>`,
			expected: "a\n\nb",
		},
		{
			desc:     "br at the end of a div",
			input:    `<pre><div>a<br></div><div>b</div></pre>`,
			expected: "a\nb",
		},
		{
			desc:     "br after a div",
			input:    `<pre><div>a</div><br>b</pre>`,
			expected: "a\n\nb",
		},
		{
			desc:     "newline between divs",
			input:    "<pre><div>a</div>\n<div>b</div></pre>",
			expected: "a\n\nb",
		},
		{
			desc:     "newline after a div",
			input:    "<pre><div>a</div>\nb</pre>",
			expected: "a\n\nb",
		},
		{
			// differs from the browser: the margin of the paragraphs is not kept
			desc:     "paragraphs",
			input:    `<pre><p>a</p><p>b</p></pre>`,
			expected: "a\nb",
		},

		// - - - code - - - //
		{
			// differs from the browser: websites use css to display the code tags as blocks
			desc:     "one code tag per line",
			input:    `<pre><code>a</code><code>b</code></pre>`,
			expected: "a\nb",
		},
		{
			// same as the empty div: an empty block has no height
			desc:     "three code tags with an empty one",
			input:    `<pre><code>a</code><code></code><code>b</code></pre>`,
			expected: "a\nb",
		},
		{
			desc:     "code tags with newline at the end",
			input:    "<pre><code>a\n</code><code>b</code></pre>",
			expected: "a\nb",
		},
		{
			desc:     "code tags with newline between",
			input:    "<pre><code>a</code>\n<code>b</code></pre>",
			expected: "a\nb",
		},
		{
			desc:     "code tags with space between",
			input:    `<pre><code>a</code> <code>b</code></pre>`,
			expected: "a b",
		},
		{
			desc:     "code tags with text between",
			input:    `<pre><code>a</code>x<code>b</code></pre>`,
			expected: "axb",
		},
		{
			desc:     "code tags inside of spans",
			input:    `<pre><span><code>a</code></span><span><code>b</code></span></pre>`,
			expected: "ab",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			pre := parseFirstPre(t, tC.input)

			output := CollectCodeText(pre)
			if output != tC.expected {
				t.Errorf("expected %q but got %q", tC.expected, output)
			}
		})
	}
}

func TestCollectCodeBlock(t *testing.T) {
	testCases := []struct {
		desc             string
		input            string
		expectedCode     string
		expectedLanguage string
	}{
		{
			desc:             "one trailing newline is removed",
			input:            "<pre>a\n\n</pre>",
			expectedCode:     "a\n",
			expectedLanguage: "",
		},
		{
			desc:             "language on pre",
			input:            `<pre class="language-go">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "language on code",
			input:            `<pre><code class="hljs language-js">a</code></pre>`,
			expectedCode:     "a",
			expectedLanguage: "js",
		},
		{
			desc:             "lang prefix",
			input:            `<pre class="prettyprint lang-py">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "py",
		},
		{
			desc:             "the first language wins",
			input:            `<pre class="language-one"><code class="language-two">a</code></pre>`,
			expectedCode:     "a",
			expectedLanguage: "one",
		},
		{
			desc:             "the prefix must be at the start of the class",
			input:            `<pre class="slang-x highlight-language-y">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "only the prefix",
			input:            `<pre class="language-">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "backtick in the language",
			input:            "<pre class=\"language-a`b\">a</pre>",
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "language of other tags is ignored",
			input:            `<pre><span class="language-x">a</span></pre>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},

		// - - - attributes - - - //
		{
			desc:             "data-lang on pre",
			input:            `<pre data-lang="go">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "data-language on code",
			input:            `<pre><code data-language="go">a</code></pre>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "class wins over data-lang",
			input:            `<pre class="language-go" data-lang="golang">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "data-lang on pre wins over class on code",
			input:            `<pre data-lang="one"><code class="language-two">a</code></pre>`,
			expectedCode:     "a",
			expectedLanguage: "one",
		},
		{
			desc:             "data-lang with a space",
			input:            `<pre data-lang="java script">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "the lang attribute is the natural language",
			input:            `<pre lang="en">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},

		// - - - class pair - - - //
		{
			desc:             "class pair highlight",
			input:            `<pre class="highlight go">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "class pair sourceCode",
			input:            `<pre class="sourceCode go"><code class="sourceCode go">a</code></pre>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "only highlight",
			input:            `<pre class="highlight">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "highlight with more than one other class",
			input:            `<pre class="highlight go notranslate">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},

		{
			desc:             "class pair with a backtick in the language",
			input:            "<pre class=\"highlight a`b\">a</pre>",
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "class pair in the wrong order",
			input:            `<pre class="go highlight">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},

		// - - - wrapper - - - //
		{
			desc:             "language on the parent",
			input:            `<div class="language-go highlight"><pre>a</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "language on the grandparent",
			input:            `<div class="language-go"><div class="highlight"><pre>a</pre></div></div>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "class pair on the parent",
			input:            `<figure class="highlight go"><pre>a</pre></figure>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "the closest wrapper wins",
			input:            `<div class="language-one"><div class="language-two"><pre>a</pre></div></div>`,
			expectedCode:     "a",
			expectedLanguage: "two",
		},
		{
			desc:             "the code block wins over the wrapper",
			input:            `<div class="language-one"><pre class="language-two">a</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "two",
		},
		{
			desc:             "wrapper at the maximum depth",
			input:            `<div class="language-go"><div><div><pre>a</pre></div></div></div>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "wrapper is too far away",
			input:            `<div class="language-go"><div><div><div><pre>a</pre></div></div></div></div>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "lang prefix on a wrapper is the natural language",
			input:            `<div class="lang-en"><pre>a</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "language between a lot of other classes on a wrapper",
			input:            `<div class="not-prose relative my-6 overflow-hidden rounded-xl border border-gray-200 language-go bg-gray-50 text-sm dark:border-gray-800 dark:bg-gray-900" id="example" data-copy="true" style="color: red"><pre>a</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "wrapper with an extremely long class",
			input:            `<div class="language-go ` + strings.Repeat("a", 1000) + `"><pre>a</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "backtick in the language of a wrapper",
			input:            "<div class=\"language-a`b\"><pre>a</pre></div>",
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "multiple code blocks inside of the same wrapper",
			input:            `<div class="language-go"><pre>a</pre><pre class="language-js">b</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "data-lang on a wrapper is ignored",
			input:            `<div data-lang="go"><pre>a</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},

		// - - - brush - - - //
		{
			desc:             "mdn",
			input:            `<pre class="brush: js notranslate">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "js",
		},
		{
			desc:             "syntaxhighlighter with parameters",
			input:            `<pre class="brush: php; gutter: false">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "php",
		},
		{
			desc:             "syntaxhighlighter without spaces",
			input:            `<pre class="brush:php;gutter:false">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "php",
		},
		{
			desc:             "brush without a language",
			input:            `<pre class="brush:">a</pre>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},

		// - - - github - - - //
		{
			desc:             "github",
			input:            `<div class="highlight highlight-source-go notranslate position-relative"><pre>a</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "go",
		},
		{
			desc:             "github without a source language",
			input:            `<div class="highlight highlight-text-html-basic notranslate position-relative"><pre>a</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},

		// - - - sphinx - - - //
		{
			desc:             "sphinx",
			input:            `<div class="highlight-python3 notranslate"><div class="highlight"><pre>a</pre></div></div>`,
			expectedCode:     "a",
			expectedLanguage: "python3",
		},
		{
			desc:             "sphinx default",
			input:            `<div class="highlight-default notranslate"><div class="highlight"><pre>a</pre></div></div>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "sphinx none",
			input:            `<div class="highlight-none notranslate"><div class="highlight"><pre>a</pre></div></div>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
		{
			desc:             "other class with the highlight prefix",
			input:            `<div class="highlight-box"><pre>a</pre></div>`,
			expectedCode:     "a",
			expectedLanguage: "",
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			pre := parseFirstPre(t, tC.input)

			code, language := CollectCodeBlock(pre)
			if code != tC.expectedCode {
				t.Errorf("expected code %q but got %q", tC.expectedCode, code)
			}
			if language != tC.expectedLanguage {
				t.Errorf("expected language %q but got %q", tC.expectedLanguage, language)
			}
		})
	}
}
