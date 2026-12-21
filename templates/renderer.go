package templates

import (
	"bytes"
	"embed"
	"html/template"
)

//go:embed *.gohtml
var files embed.FS

var templates = template.Must(template.ParseFS(files, "*.gohtml"))

// Assets are the page settings fixed at startup.
type Assets struct {
	Stylesheets []string // href for the page's <link rel="stylesheet">
	Scripts     []string
}

// Renderer turns markdown files into complete HTML pages.
type Renderer struct{ assets Assets }

func NewRenderer(assets Assets) *Renderer {
	return &Renderer{assets: assets}
}

func (r *Renderer) RenderPage(p Page) ([]byte, error) {
	data, err := buildPageView(p, r.assets)
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer
	if err := templates.ExecuteTemplate(&out, "page.gohtml", data); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}
