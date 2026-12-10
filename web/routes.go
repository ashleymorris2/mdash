package web

import (
	"io/fs"
	"net/http"
)

func Routes(content fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", newMarkdownHandler(content))

	return mux
}
