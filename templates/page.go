package templates

import (
	"html/template"
	"mdash/content"
	"mdash/markdown"
	"path"
	"strings"
)

type Page struct {
	Name       string        // file path, for the fallback title
	Source     []byte        // markdown
	Tree       *content.Node // nil means no sidebar
	CurrentURL string
}

type pageView struct {
	Title string
	Body  template.HTML
	Nav   *navView
	Assets
}

func buildPageView(page Page, assets Assets) (pageView, error) {
	body, title, err := markdown.Render(page.Source)
	if err != nil {
		return pageView{}, err
	}

	if title == "" {
		title = strings.TrimSuffix(path.Base(page.Name), ".md")
	}

	return pageView{
		Title:  title,
		Body:   template.HTML(body),
		Assets: assets,
		Nav:    buildNavView(page.Tree, page.CurrentURL),
	}, nil
}
