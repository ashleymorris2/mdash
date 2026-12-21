package web

import (
	"io/fs"
	"mdash/assets"
	"mdash/markdown"
	"mdash/templates"
	"net/http"
)

const assetsPrefix = "/_mdash/"

const (
	stylesPrefix  = assetsPrefix + "styles/"
	highlightPath = assetsPrefix + "highlight.css"
)

func Routes(content fs.FS, style, codeTheme string) (http.Handler, error) {
	highlightCSS, err := markdown.HighlightCSS(codeTheme)
	if err != nil {
		return nil, err
	}

	// styles, err := fs.Sub(assets.FS, "styles")
	// if err != nil {
	// 	return nil, err
	// }

	renderer := templates.NewRenderer(
		templates.Assets{
			Stylesheets: []string{
				assetsPrefix + "base.css",
				highlightPath,
				assetsPrefix + "layout.css",
				stylesPrefix + style + ".css",
			},
			Scripts: []string{
				assetsPrefix + "js/theme-toggle.js",
			},
		},
	)

	mux := http.NewServeMux()
	mux.Handle("GET "+assetsPrefix, http.StripPrefix(assetsPrefix, http.FileServerFS(assets.FS)))
	mux.Handle("GET "+highlightPath, newBytesHandler("text/css; charset=utf-8", highlightCSS))
	mux.Handle("GET /", newContentHandler(content, renderer))

	return mux, nil
}
