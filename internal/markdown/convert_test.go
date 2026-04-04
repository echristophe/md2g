package markdown

import (
	"strings"
	"testing"
)

func TestToHTML_structure(t *testing.T) {
	out, err := ToHTML([]byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "<!DOCTYPE html>") {
		t.Error("missing DOCTYPE")
	}
	if !strings.Contains(out, "<body>") || !strings.Contains(out, "</body>") {
		t.Error("missing body tags")
	}
	if !strings.Contains(out, `<meta charset="utf-8">`) {
		t.Error("missing charset meta tag")
	}
}

func TestToHTML_empty(t *testing.T) {
	out, err := ToHTML([]byte(""))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "<body>") {
		t.Error("expected valid HTML document for empty input")
	}
}

var renderCases = []struct {
	name     string
	input    string
	contains string
}{
	{"heading h1", "# Title", "<h1"},
	{"heading h2", "## Sub", "<h2"},
	{"bold", "**bold**", "<strong>bold</strong>"},
	{"italic", "_italic_", "<em>italic</em>"},
	{"unordered list", "- item", "<ul>"},
	{"ordered list", "1. item", "<ol>"},
	{"inline code", "`code`", "<code>"},
	{"fenced code block", "```\ncode\n```", "<code>"},
	{"link", "[text](http://example.com)", `href="http://example.com"`},
	{"blockquote", "> quote", "<blockquote>"},
	{"strikethrough (GFM)", "~~strike~~", "<del>strike</del>"},
	{"table (GFM)", "| a | b |\n|---|---|\n| 1 | 2 |", "<table>"},
	{"raw HTML passthrough", "<div>raw</div>", "<div>raw</div>"},
}

func TestToHTML_elements(t *testing.T) {
	for _, tc := range renderCases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := ToHTML([]byte(tc.input))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out, tc.contains) {
				t.Errorf("expected output to contain %q\ngot:\n%s", tc.contains, out)
			}
		})
	}
}

func TestToHTML_headingIDs(t *testing.T) {
	out, err := ToHTML([]byte("# My Heading"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `id="`) {
		t.Error("expected auto-generated heading ID")
	}
}
