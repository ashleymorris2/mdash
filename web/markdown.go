package web

import (
	"errors"
	"io/fs"
	"log/slog"
	"mdash/templates"
	"net/http"
	"path"
	"strings"
)

type markdownHandler struct {
	content fs.FS
}

func newMarkdownHandler(content fs.FS) http.Handler {
	return &markdownHandler{content: content}
}

func (m *markdownHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := m.resolve(r.URL.Path)
	src, err := fs.ReadFile(m.content, name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		slog.Error("read markdown", "name", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	html, err := templates.RenderPage(name, src)
	if err != nil {
		slog.Error("render markdown", "name", name, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(html)
}

func (m *markdownHandler) resolve(urlPath string) string {
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")

	if name == "" {
		if info, err := fs.Stat(m.content, "index.md"); err == nil && !info.IsDir() {
			return "index.md"
		}
		if info, err := fs.Stat(m.content, "readme.md"); err == nil && !info.IsDir() {
			return "readme.md"
		}
	}

	if path.Ext(name) != ".md" {
		if info, err := fs.Stat(m.content, name); err == nil && info.IsDir() {
			return path.Join(name, "index.md")
		}
		name += ".md"
	}

	return name
}
