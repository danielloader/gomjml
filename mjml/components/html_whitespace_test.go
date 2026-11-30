package components

import (
	"strings"
	"testing"
	"time"
)

// Expected values are MJML 4.16.1's output for the same mj-text content.
func TestCollapseHTMLWhitespace(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"pre kept", "<p>x</p>   <pre>  a\n  b  </pre>   <p>y</p>", "<p>x</p><pre>  a\n  b  </pre><p>y</p>"},
		{"inline text", "<a href=\"x\">  link  </a>  text", "<a href=\"x\">link </a>text"},
		{"comment between blocks", "<p>a</p>\n<!-- c -->\n<p>b</p>", "<p>a</p><!-- c --><p>b</p>"},
		{"unclosed lt is text", "a<b  c", "a<b c"},
		{"whitespace between attributes", "<span\n  class=\"a\"\n>x</span> <a href=\"x\"   title=\"y\">l</a>", "<span class=\"a\">x</span> <a href=\"x\" title=\"y\">l</a>"},
		{"whitespace in pre start tag", "<pre class=\"x\"\n  id=\"y\">a\n  b</pre>", "<pre class=\"x\" id=\"y\">a\n  b</pre>"},
		{"quoted value kept", "<span  title=\"a   b\nc\" data-x='p  q'>x</span>", "<span title=\"a   b\nc\" data-x='p  q'>x</span>"},
		{"end tag", "<p>a</p\n>", "<p>a</p>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := collapseHTMLWhitespace(tc.in); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// Text full of '<' that never closes, and long runs of end tags, must not
// make the collapse rescan its input for every tag.
func TestCollapseHTMLWhitespaceIsLinear(t *testing.T) {
	inputs := map[string]string{
		"unclosed lt":    strings.Repeat("a<b ", 50000),
		"unclosed quote": strings.Repeat(`<b x="`, 30000),
		"end tags":       strings.Repeat("<b>x", 30000) + strings.Repeat("</b> ", 30000),
		"nobr":           strings.Repeat("<nobr>x", 20000) + strings.Repeat("</nobr> ", 20000),
	}
	for name, in := range inputs {
		start := time.Now()
		collapseHTMLWhitespace(in)
		if d := time.Since(start); d > 3*time.Second {
			t.Errorf("%s: %d bytes took %v", name, len(in), d)
		}
	}
}
