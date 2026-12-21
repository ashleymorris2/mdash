package templates

import (
	"bytes"
	"embed"
	"html/template"
	"mdash/content"
	"mdash/markdown"
	"path"
	"strings"
)

//go:embed *.gohtml
var files embed.FS

var templates = template.Must(template.ParseFS(files, "*.gohtml"))

type Page struct {
	Name       string        // file path, for the fallback title
	Source     []byte        // markdown
	Tree       *content.Node // nil means no sidebar
	CurrentURL string        // unused until step 2
}

// Options are the page settings fixed at startup.
type Options struct {
	Stylesheets []string // href for the page's <link rel="stylesheet">
	Scripts     []string
}

type pageView struct {
	Title string
	Body  template.HTML
	Nav   *content.Node // add
	Options
}

// Renderer turns markdown files into complete HTML pages.
type Renderer struct{ opts Options }

func NewRenderer(opts Options) *Renderer {
	return &Renderer{opts: opts}
}

func (r *Renderer) RenderPage(p Page) ([]byte, error) {
	body, title, err := markdown.Render(p.Source)
	if err != nil {
		return nil, err
	}
	if title == "" {
		title = strings.TrimSuffix(path.Base(p.Name), ".md")
	}

	var out bytes.Buffer
	data := pageView{Title: title, Body: template.HTML(body), Options: r.opts, Nav: p.Tree}
	if err := templates.ExecuteTemplate(&out, "page.gohtml", data); err != nil {
		return nil, err
	}

	return out.Bytes(), nil
}
