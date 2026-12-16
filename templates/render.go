package templates

import (
	"bytes"
	"embed"
	"html/template"
	"mdash/markdown"
	"path"
	"strings"
)

//go:embed page.gohtml
var templates embed.FS

var pageTemplate = template.Must(template.ParseFS(templates, "page.gohtml"))

type page struct {
	Title string
	Body  template.HTML
	Options
}

// Options are the page settings fixed at startup.
type Options struct {
	Stylesheets []string // href for the page's <link rel="stylesheet">
	Scripts     []string
}

// Renderer turns markdown files into complete HTML pages.
type Renderer struct{ opts Options }

func NewRenderer(opts Options) *Renderer {
	return &Renderer{opts: opts}
}

func (r *Renderer) RenderPage(name string, src []byte) ([]byte, error) {
	body, title, err := markdown.Render(src)
	if err != nil {
		return nil, err
	}
	if title == "" {
		title = strings.TrimSuffix(path.Base(name), ".md")
	}

	var out bytes.Buffer
	data := page{Title: title, Body: template.HTML(body), Options: r.opts}
	if err := pageTemplate.Execute(&out, data); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}
