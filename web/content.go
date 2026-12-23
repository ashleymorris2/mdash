package web

import (
	"errors"
	"io/fs"
	"log/slog"
	"mdash/content"
	"mdash/templates"
	"net/http"
	"net/url"
)

// pageRenderer turns a markdown file's source into a complete HTML page.
// filename is the file's path within the content FS.
type pageRenderer interface {
	RenderPage(p templates.Page) ([]byte, error)
}

type treeSource interface {
	Tree() *content.Node
}

// contentHandler serves the user's content directory.
//
// Each request path is mapped by content.Resolve to a rendered
// markdown page, an image asset, a redirect to the canonical URL, or a 404.
//
// Hidden paths and files that are neither markdown nor an
// allowed asset type are never served.
type contentHandler struct {
	// content is the directory being served. It should be confined to its
	// root (e.g. os.Root.FS) so that no request can read outside it.
	content  fs.FS
	site     treeSource
	renderer pageRenderer
}

// newContentHandler returns a handler serving content, rendering markdown
// pages with renderer.
func newContentHandler(content fs.FS, treeSource treeSource, renderer pageRenderer) http.Handler {
	return &contentHandler{content: content, site: treeSource, renderer: renderer}
}

func (c *contentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	res, err := content.Resolve(c.content, r.URL.Path)
	if err != nil {
		slog.Error("resolve", "path", r.URL.Path, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	switch res.Type {
	case content.Page:
		c.serveMarkdown(w, r, res.File)
	case content.Asset:
		http.ServeFileFS(w, r, c.content, res.File)
	case content.Redirect:
		location := (&url.URL{Path: res.Location}).EscapedPath()
		// Temporary, because adding or removing a file can change a page's
		// canonical URL, and browsers cache permanent redirects.
		http.Redirect(w, r, location, http.StatusTemporaryRedirect)
	default:
		http.NotFound(w, r)
	}
}

func (c *contentHandler) serveMarkdown(w http.ResponseWriter, r *http.Request, name string) {
	source, err := fs.ReadFile(c.content, name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		slog.Error("read markdown", "name", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	html, err := c.renderer.RenderPage(
		templates.Page{
			Name:       name,
			Source:     source,
			Tree:       c.site.Tree(),
			CurrentURL: r.URL.Path,
		},
	)
	if err != nil {
		slog.Error("render markdown", "name", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(html)
}
