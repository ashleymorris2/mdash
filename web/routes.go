package web

import (
	"io/fs"
	"mdash/styles"
	"mdash/templates"
	"net/http"
)

const assetsPrefix = "/_mdash/"

const stylesPrefix = assetsPrefix + "styles/"

func Routes(content fs.FS, style string) http.Handler {
	mux := http.NewServeMux()
	renderer := templates.NewRenderer(
		templates.Options{
			Stylesheet: stylesPrefix + style + ".css",
		},
	)

	mux.Handle("GET "+stylesPrefix, http.StripPrefix(stylesPrefix, http.FileServerFS(styles.FS)))
	mux.Handle("GET /", newContentHandler(content, renderer))

	return mux
}
