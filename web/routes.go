package web

import (
	"io/fs"
	"mdash/markdown"
	"mdash/styles"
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

	renderer := templates.NewRenderer(
		templates.Options{
			Stylesheets: []string{
				stylesPrefix + style + ".css",
				highlightPath,
			},
		},
	)

	mux := http.NewServeMux()
	mux.Handle("GET "+stylesPrefix, http.StripPrefix(stylesPrefix, http.FileServerFS(styles.FS)))
	mux.Handle("GET "+highlightPath, newBytesHandler("text/css; charset=utf-8", highlightCSS))
	mux.Handle("GET /", newContentHandler(content, renderer))

	return mux, nil
}
