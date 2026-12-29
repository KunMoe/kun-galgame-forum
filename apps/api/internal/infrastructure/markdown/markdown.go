// Package markdown parses stored Markdown and reads references out of it. It
// renders nothing: the API answers a structured document, built in
// internal/platform/content from the tree ParseStored returns.
package markdown

import (
	mathjax "github.com/litao91/goldmark-mathjax"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

var stored = goldmark.New(
	goldmark.WithExtensions(extension.GFM, mathjax.MathJax, spoilerExtension{}),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
).Parser()

func ParseStored(source string) (ast.Node, []byte) {
	src := []byte(NormalizeStoredContent(source))
	ctx := parser.NewContext(parser.WithIDs(newUnicodeIDs()))
	return stored.Parse(text.NewReader(src), parser.WithContext(ctx)), src
}
