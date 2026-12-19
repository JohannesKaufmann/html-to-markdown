package domutils

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"golang.org/x/net/html"
)

func TestRemoveLineNumberTables(t *testing.T) {
	runs := []struct {
		desc  string
		input string

		expectedBefore string
		expectedAfter  string
	}{
		{
			desc:  "line numbers are removed",
			input: `<table><tr><td><pre>1<br>2</pre></td><td><pre>a<br>b</pre></td></tr></table>`,
			expectedBefore: `
├─body
│ ├─table
│ │ ├─tbody
│ │ │ ├─tr
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "1"
│ │ │ │ │ │ ├─br
│ │ │ │ │ │ ├─#text "2"
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "a"
│ │ │ │ │ │ ├─br
│ │ │ │ │ │ ├─#text "b"
			`,
			expectedAfter: `
├─body
│ ├─pre
│ │ ├─#text "a"
│ │ ├─br
│ │ ├─#text "b"
			`,
		},
		{
			desc:  "table already inside pre (jekyll highlight tag)",
			input: `<pre><code><table><tr><td><pre>1</pre></td><td><pre>a</pre></td></tr></table></code></pre>`,
			expectedBefore: `
├─body
│ ├─pre
│ │ ├─code
│ │ │ ├─table
│ │ │ │ ├─tbody
│ │ │ │ │ ├─tr
│ │ │ │ │ │ ├─td
│ │ │ │ │ │ │ ├─pre
│ │ │ │ │ │ │ │ ├─#text "1"
│ │ │ │ │ │ ├─td
│ │ │ │ │ │ │ ├─pre
│ │ │ │ │ │ │ │ ├─#text "a"
			`,
			expectedAfter: `
├─body
│ ├─pre
│ │ ├─code
│ │ │ ├─#text "a"
			`,
		},
		{
			desc:  "not line numbers: multiple rows",
			input: `<table><tr><td><pre>1</pre></td><td><pre>a</pre></td></tr><tr><td><pre>2</pre></td><td><pre>b</pre></td></tr></table>`,
			expectedBefore: `
├─body
│ ├─table
│ │ ├─tbody
│ │ │ ├─tr
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "1"
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "a"
│ │ │ ├─tr
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "2"
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "b"
			`,
			expectedAfter: `
├─body
│ ├─table
│ │ ├─tbody
│ │ │ ├─tr
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "1"
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "a"
│ │ │ ├─tr
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "2"
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "b"
			`,
		},
		{
			desc:  "not line numbers: first cell without pre",
			input: `<table><tr><td>1</td><td><pre>a</pre></td></tr></table>`,
			expectedBefore: `
├─body
│ ├─table
│ │ ├─tbody
│ │ │ ├─tr
│ │ │ │ ├─td
│ │ │ │ │ ├─#text "1"
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "a"
			`,
			expectedAfter: `
├─body
│ ├─table
│ │ ├─tbody
│ │ │ ├─tr
│ │ │ │ ├─td
│ │ │ │ │ ├─#text "1"
│ │ │ │ ├─td
│ │ │ │ │ ├─pre
│ │ │ │ │ │ ├─#text "a"
			`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			tester.ExpectRepresentation(t, doc, "before", run.expectedBefore)

			RemoveLineNumberTables(context.TODO(), doc)

			tester.ExpectRepresentation(t, doc, "output", run.expectedAfter)
		})
	}
}

func TestRemoveLineNumberTables_Language(t *testing.T) {
	runs := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc:     "hexo: language from figure",
			input:    `<figure class="highlight go"><table><tr><td><pre>1</pre></td><td><pre>a</pre></td></tr></table></figure>`,
			expected: `<figure class="highlight go"><pre class="language-go">a</pre></figure>`,
		},
		{
			desc:     "mkdocs: language from div",
			input:    `<div class="language-py highlight"><table><tr><td><pre>1</pre></td><td><div><pre>a</pre></div></td></tr></table></div>`,
			expected: `<div class="language-py highlight"><div><pre class="language-py">a</pre></div></div>`,
		},
		{
			desc:     "existing class on pre is kept",
			input:    `<figure class="highlight go"><table><tr><td><pre>1</pre></td><td><pre class="chroma">a</pre></td></tr></table></figure>`,
			expected: `<figure class="highlight go"><pre class="chroma language-go">a</pre></figure>`,
		},
		{
			desc:     "language of the code wins over the wrapper",
			input:    `<figure class="highlight go"><table><tr><td><pre>1</pre></td><td><pre><code class="language-html">a</code></pre></td></tr></table></figure>`,
			expected: `<figure class="highlight go"><pre><code class="language-html">a</code></pre></figure>`,
		},
		{
			desc:     "no language",
			input:    `<div class="highlight"><table><tr><td><pre>1</pre></td><td><pre>a</pre></td></tr></table></div>`,
			expected: `<div class="highlight"><pre>a</pre></div>`,
		},
	}
	for _, run := range runs {
		t.Run(run.desc, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")

			RemoveLineNumberTables(context.TODO(), doc)

			// The parsed doc is the <body> node.
			var buf bytes.Buffer
			for child := doc.FirstChild; child != nil; child = child.NextSibling {
				if err := html.Render(&buf, child); err != nil {
					t.Fatal(err)
				}
			}
			if actual := strings.TrimSpace(buf.String()); actual != run.expected {
				t.Errorf("expected\n%s\nbut got\n%s", run.expected, actual)
			}
		})
	}
}

func TestIsConsecutiveLineNumbers(t *testing.T) {
	runs := []struct {
		input    string
		expected bool
	}{
		{input: `<pre>1</pre>`, expected: true},
		{input: `<pre>1<br>2<br>3</pre>`, expected: true},
		{input: `<pre>1
2
3
</pre>`, expected: true},
		{input: `<pre><span>1</span><span>2</span></pre>`, expected: true},
		{input: `<pre>41<br>42</pre>`, expected: true},
		{input: `<pre>0<br>1</pre>`, expected: true},
		{input: `<pre> 9<br>10</pre>`, expected: true},

		{input: `<pre></pre>`, expected: false},
		{input: `<pre>1<br>1</pre>`, expected: false},
		{input: `<pre>1<br>3</pre>`, expected: false},
		{input: `<pre>2<br>1</pre>`, expected: false},
		{input: `<pre>-1<br>0</pre>`, expected: false},
		{input: `<pre>1.<br>2.</pre>`, expected: false},
		{input: `<pre>Step 1</pre>`, expected: false},
		{input: `<pre>99999999999999999999999</pre>`, expected: false},
	}
	for _, run := range runs {
		t.Run(run.input, func(t *testing.T) {
			doc := tester.Parse(t, run.input, "")
			pre := dom.FindFirstNode(doc, nameIsPre)

			if actual := isConsecutiveLineNumbers(pre); actual != run.expected {
				t.Errorf("expected %v but got %v", run.expected, actual)
			}
		})
	}
}
