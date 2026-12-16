package markdown

import (
	"bytes"
	"strings"

	alert "github.com/yuin/goldmark-alert"
	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

const DefaultHighlightTheme = "github"

var p = parser.New(
	parser.WithExtensions(
		extension.NewGFMParser(),
		alert.NewParser(),
		highlightParser(),
	),
	parser.WithAutoHeadingID(),
)

var r = html.New(
	html.WithExtensions(
		extension.NewGFMHTMLRenderer(),
		alert.NewHTMLRenderer(),
		highlightRenderer(),
	),
)

// Render converts src to HTML. title is the text of the document's first
// level-1 heading, or "" if it has none.
func Render(src []byte) (body []byte, title string, err error) {
	doc := p.Parse(src)

	var out bytes.Buffer
	if err := r.Render(&out, src, doc); err != nil {
		return nil, "", err
	}

	return out.Bytes(), firstHeading(src, doc), nil
}

// firstHeading returns the source text of the document's first level-1
// heading, or "" if it has none.
func firstHeading(src []byte, doc ast.Node) string {
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level == 1 {
			var title strings.Builder
			for _, seg := range h.Source() {
				title.Write(seg.Bytes(src))
			}
			return title.String()
		}
	}

	return ""
}
