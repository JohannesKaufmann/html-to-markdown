package escape

import (
	"testing"
)

func TestEscapeHTML(t *testing.T) {
	runs := []struct {
		name  string
		input string

		expected string
	}{
		{"empty", ``, ``},
		{"no html characters", `some text`, `some text`},

		// - - - "<" - - - //
		{"tag", `<b>`, `&lt;b>`},
		{"closing tag", `</b>`, `&lt;/b>`},
		{"comment", `<!-- a -->`, `&lt;!-- a -->`},
		{"processing instruction", `<?php`, `&lt;?php`},
		{"autolink", `<https://a.com>`, `&lt;https://a.com>`},
		{"email autolink with digit", `<1@a.com>`, `&lt;1@a.com>`},
		{"email autolink with equal sign", `<=1@a.com>`, `&lt;=1@a.com>`},
		{"at the end", `a <`, `a &lt;`},
		{"equal sign at the end", `a <=`, `a &lt;=`},
		{"before another", `<< a`, `&lt;< a`},

		{"before a space", `a < b`, `a < b`},
		{"before a newline", "a <\nb", "a <\nb"},
		{"with equal sign before a space", `a <= b`, `a <= b`},

		// - - - ">" - - - //
		{"greater than", `a > b -> c`, `a > b -> c`},

		// - - - "&" - - - //
		{"named entity", `&lt;`, `&amp;lt;`},
		{"decimal entity", `&#60;`, `&amp;#60;`},
		{"hexadecimal entity", `&#x3C; &#X3c;`, `&amp;#x3C; &amp;#X3c;`},
		{"already escaped entity", `&amp;lt;`, `&amp;amp;lt;`},

		{"ampersand", `a & b, AT&T, a && b;`, `a & b, AT&T, a && b;`},
		{"entity without semicolon", `?a=1&lt=2`, `?a=1&lt=2`},
	}
	for _, run := range runs {
		t.Run(run.name, func(t *testing.T) {
			actual := EscapeHTML(run.input)
			if actual != run.expected {
				t.Errorf("expected %q but got %q", run.expected, actual)
			}
		})
	}
}
