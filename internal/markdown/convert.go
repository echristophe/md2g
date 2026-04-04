package markdown

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,        // tables, strikethrough, task lists, linkify
		extension.Footnote,
	),
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(),
	),
	goldmark.WithRendererOptions(
		html.WithUnsafe(), // preserve raw HTML in source files
		html.WithXHTML(),
	),
)

// ToHTML converts Markdown source to an HTML document string suitable for
// import into Google Drive as application/vnd.google-apps.document.
func ToHTML(src []byte) (string, error) {
	var body bytes.Buffer
	if err := md.Convert(src, &body); err != nil {
		return "", err
	}

	// Wrap in a minimal HTML document so Drive's importer picks up structure.
	doc := "<!DOCTYPE html>\n<html>\n<head><meta charset=\"utf-8\"></head>\n<body>\n" +
		body.String() +
		"</body>\n</html>\n"
	return doc, nil
}
