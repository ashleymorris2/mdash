package templates

import (
	"bytes"
	"embed"
	"html/template"
	"path"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

//go:embed page.gohtml
var templates embed.FS

var pageTemplate = template.Must(template.ParseFS(templates, "page.gohtml"))

var markdown = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		highlighting.NewHighlighting(
			highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
		),
	),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

type page struct {
	Title      string
	Body       template.HTML
	Stylesheet string
}

type Options struct {
	Stylesheet string // href for the page's <link rel="stylesheet">
}

type Renderer struct{ opts Options }

func NewRenderer(opts Options) *Renderer {
	return &Renderer{opts: opts}
}

func (r *Renderer) RenderPage(name string, src []byte) ([]byte, error) {
	doc := markdown.Parser().Parse(text.NewReader(src))

	var body bytes.Buffer
	if err := markdown.Renderer().Render(&body, src, doc); err != nil {
		return nil, err
	}

	title := firstHeading(src, doc)
	if title == "" {
		title = strings.TrimSuffix(path.Base(name), ".md")
	}

	var out bytes.Buffer
	data := page{Title: title, Body: template.HTML(body.String()), Stylesheet: r.opts.Stylesheet}
	if err := pageTemplate.Execute(&out, data); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}

// firstHeading returns the source text of the document's first level-1 heading,
// or "" if it has none.
func firstHeading(src []byte, doc ast.Node) string {
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level == 1 {
			return string(h.Lines().Value(src))
		}
	}

	return ""
}
