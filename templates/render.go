package templates

import (
	"bytes"
	"embed"
	"html/template"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

//go:embed page.gohtml
var templates embed.FS

var pageTemplate = template.Must(template.ParseFS(templates, "page.gohtml"))

var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

type page struct {
	Title string
	Body  template.HTML
}

func RenderPage(src []byte) ([]byte, error) {
	doc := markdown.Parser().Parse(text.NewReader(src))

	var body bytes.Buffer
	if err := markdown.Renderer().Render(&body, src, doc); err != nil {
		return nil, err
	}

	var out bytes.Buffer
	data := page{Title: "Test Me", Body: template.HTML(body.String())}
	if err := pageTemplate.Execute(&out, data); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}
