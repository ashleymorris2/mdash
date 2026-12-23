package web

import (
	"html"
	"io/fs"
	"mdash/content"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func file(data string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(data)} }

func TestRoutes(t *testing.T) {
	files := fstest.MapFS{
		"index.md":         file("# Home"),
		"docs/index.md":    file("# Docs"),
		"my docs/index.md": file("# Spaced"),
		"img/a.png":        file("\x89PNG\r\n\x1a\n"),
		"LICENSE":          file("MIT"),
		".git/config":      file("secret"),
		".mdash/fake.md":   file("# should never be served"),
		"code.md":          file("```go\nfunc main() {}\n```\n"),
	}
	handler, err := Routes(files, newSite(t, files), "default", "github")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name         string
		url          string
		wantStatus   int
		wantType     string
		wantLocation string
		wantBody     string
		notWantBody  string
	}{
		{
			name:       "home page links the highlight stylesheet",
			url:        "/",
			wantStatus: http.StatusOK,
			wantBody:   `href="/_mdash/highlight.css"`,
		},
		{
			name:       "highlight stylesheet is served as CSS",
			url:        "/_mdash/highlight.css",
			wantStatus: http.StatusOK,
			wantType:   "text/css",
			wantBody:   "@layer highlight",
		},
		{
			name:       "code blocks are highlighted with classes",
			url:        "/code",
			wantStatus: http.StatusOK,
			wantBody:   `<span class="kd">func</span>`,
		},
		{
			name:       "home page links the default stylesheet",
			url:        "/",
			wantStatus: http.StatusOK,
			wantType:   "text/html",
			wantBody:   `href="/_mdash/styles/default.css"`,
		},
		{
			name:       "default stylesheet is served",
			url:        "/_mdash/styles/default.css",
			wantStatus: http.StatusOK,
			wantType:   "text/css",
		},
		{
			name:       "unknown stylesheet is not found",
			url:        "/_mdash/styles/nope.css",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "old styles prefix is gone",
			url:        "/styles/default.css",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "content cannot appear under the assets prefix",
			url:        "/_mdash/fake",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "hidden files are not served",
			url:        "/.git/config",
			wantStatus: http.StatusNotFound,
		},
		{
			name:         "directory redirects to trailing slash",
			url:          "/docs",
			wantStatus:   http.StatusTemporaryRedirect,
			wantLocation: "/docs/",
		},
		{
			name:         "redirect location is escaped",
			url:          "/my%20docs",
			wantStatus:   http.StatusTemporaryRedirect,
			wantLocation: "/my%20docs/",
		},
		{
			name:         "page requested with .md redirects to its canonical url",
			url:          "/code.md",
			wantStatus:   http.StatusTemporaryRedirect,
			wantLocation: "/code",
		},
		{
			name:       "image asset is served",
			url:        "/img/a.png",
			wantStatus: http.StatusOK,
			wantType:   "image/png",
		},
		{
			name:       "non-asset file is not served",
			url:        "/LICENSE",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "sidebar marks the requested page as current",
			url:        "/code",
			wantStatus: http.StatusOK,
			wantBody:   `href="/code" title="code" aria-current="page"`,
		},
		{
			name:       "sidebar marks a folder with an escaped url as current",
			url:        "/my%20docs/",
			wantStatus: http.StatusOK,
			wantBody:   `href="/my%20docs/" aria-current="page"`,
		},
		{
			name:        "sidebar does not list hidden directories",
			url:         "/",
			wantStatus:  http.StatusOK,
			wantBody:    `<nav class="sidebar"`,
			notWantBody: "fake",
		},
		{
			name:       "layout stylesheet is served as CSS",
			url:        "/_mdash/layout.css",
			wantStatus: http.StatusOK,
			wantType:   "text/css",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.url, nil))

				if rec.Code != tt.wantStatus {
					t.Fatalf("GET %s: status %d, want %d", tt.url, rec.Code, tt.wantStatus)
				}
				if got := rec.Header().Get("Content-Type"); tt.wantType != "" && !strings.HasPrefix(got, tt.wantType) {
					t.Errorf("GET %s: Content-Type %q, want prefix %q", tt.url, got, tt.wantType)
				}
				if got := rec.Header().Get("Location"); tt.wantLocation != "" && got != tt.wantLocation {
					t.Errorf("GET %s: Location %q, want %q", tt.url, got, tt.wantLocation)
				}
				if tt.wantBody != "" && !strings.Contains(rec.Body.String(), tt.wantBody) {
					t.Errorf("GET %s: body does not contain %q", tt.url, tt.wantBody)
				}
				if tt.notWantBody != "" && strings.Contains(rec.Body.String(), tt.notWantBody) {
					t.Errorf("GET %s: body should not contain %q", tt.url, tt.notWantBody)
				}
			},
		)
	}
}

// TestSidebarLinks follows sidebar links as a browser would, so names with
// characters that are special in a URL must be escaped in the page.
func TestSidebarLinks(t *testing.T) {
	names := []string{
		"plain", "my note", "faq?", "guide#intro", "100%", "a%20b", "a&b", "café",
	}
	files := fstest.MapFS{"index.md": file("# Home")}
	for _, name := range names {
		files[name+".md"] = file("page body: " + name)
		files["in "+name+"/index.md"] = file("folder body: " + name)
	}
	handler, err := Routes(files, newSite(t, files), "default", "github")
	if err != nil {
		t.Fatal(err)
	}
	get := func(target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		return rec
	}

	_, nav, _ := strings.Cut(get("/").Body.String(), `<nav class="sidebar"`)
	nav, _, _ = strings.Cut(nav, "</nav>")
	links := regexp.MustCompile(`href="([^"]*)"`).FindAllStringSubmatch(nav, -1)

	var bodies strings.Builder
	for _, link := range links {
		// A browser never sends the fragment to the server.
		target, _, _ := strings.Cut(html.UnescapeString(link[1]), "#")
		rec := get(target)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s: status %d, want %d", link[1], rec.Code, http.StatusOK)
			continue
		}
		if !strings.Contains(rec.Body.String(), `href="`+link[1]+`"`) ||
			strings.Count(rec.Body.String(), `aria-current="page"`) != 1 {
			t.Errorf("GET %s: want exactly one current page in the sidebar", link[1])
		}
		_, main, _ := strings.Cut(rec.Body.String(), "<main>")
		bodies.WriteString(html.UnescapeString(main))
	}
	for _, name := range names {
		for _, want := range []string{"page body: " + name + "</p>", "folder body: " + name + "</p>"} {
			if !strings.Contains(bodies.String(), want) {
				t.Errorf("no sidebar link leads to %q", want)
			}
		}
	}
}

func newSite(t *testing.T, fsys fs.FS) *content.Site {
	t.Helper()
	site, err := content.NewSite(fsys)
	if err != nil {
		t.Fatal(err)
	}
	return site
}
