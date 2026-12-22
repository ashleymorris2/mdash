package templates

import (
	"mdash/content"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// navFiles has a folder with an index page (guides), one without (notes),
// and one whose page is a folder note (recipes).
var navFiles = fstest.MapFS{
	"index.md":                 file("# Home"),
	"changelog.md":             file(""),
	"guides/index.md":          file(""),
	"guides/configuration.md":  file(""),
	"guides/themes.md":         file(""),
	"guides/writing/images.md": file(""),
	"guides/writing/links.md":  file(""),
	"notes/idea.md":            file(""),
	"recipes.md":               file(""),
	"recipes/bread.md":         file(""),
}

func TestBuildNavView(t *testing.T) {
	tree := buildTree(t, navFiles)

	tests := []struct {
		name    string
		current string
		want    []string // only the items that are current or open, see marked
	}{
		{
			name:    "top-level page is current and opens nothing",
			current: "/changelog",
			want:    []string{"/changelog current"},
		},
		{
			name:    "page that isn't last in its folder still opens the folder",
			current: "/guides/configuration",
			want:    []string{"/guides/ open", "/guides/configuration current"},
		},
		{
			name:    "every folder above a nested page is open",
			current: "/guides/writing/images",
			want:    []string{"/guides/ open", "/guides/writing/ open", "/guides/writing/images current"},
		},
		{
			name:    "folder is current and open on its index page",
			current: "/guides/",
			want:    []string{"/guides/ current open"},
		},
		{
			name:    "folder is current and open on its folder note",
			current: "/recipes",
			want:    []string{"/recipes current open"},
		},
		{
			name:    "page inside a folder with a folder note opens the folder",
			current: "/recipes/bread",
			want:    []string{"/recipes open", "/recipes/bread current"},
		},
		{
			name:    "home page marks nothing",
			current: "/",
			want:    nil,
		},
		{
			name:    "unknown url marks nothing",
			current: "/nope",
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got := marked(buildNavView(tree, tt.current).Items)
				if !slices.Equal(got, tt.want) {
					t.Errorf("buildNavView(%q)\n got %q\nwant %q", tt.current, got, tt.want)
				}
			},
		)
	}
}

func TestBuildNavViewKeepsEveryItem(t *testing.T) {
	var got []string
	var walk func(items []navItem)
	walk = func(items []navItem) {
		for _, item := range items {
			got = append(got, item.URL)
			walk(item.Items)
		}
	}
	walk(buildNavView(buildTree(t, navFiles), "/").Items)

	want := []string{
		"/guides/",
		"/guides/writing/",
		"/guides/writing/images",
		"/guides/writing/links",
		"/guides/configuration",
		"/guides/themes",
		"/notes/",
		"/notes/idea",
		"/recipes",
		"/recipes/bread",
		"/changelog",
	}
	if !slices.Equal(got, want) {
		t.Errorf("buildNavView items\n got %q\nwant %q", got, want)
	}
}

func TestBuildNavViewWithoutTree(t *testing.T) {
	if got := buildNavView(nil, "/"); got != nil {
		t.Errorf("buildNavView(nil) = %+v, want nil", got)
	}
}

func TestRenderPageSidebar(t *testing.T) {
	tree := buildTree(t, navFiles)

	tests := []struct {
		name    string
		page    Page
		want    []string
		notWant []string
	}{
		{
			name: "nested current page is highlighted inside open folders",
			page: Page{Name: "images.md", Tree: tree, CurrentURL: "/guides/writing/images"},
			want: []string{
				`<nav class="sidebar"`,
				`<a class="page" href="/guides/writing/images" title="images" aria-current="page">`,
				`<details open>`,
			},
		},
		{
			name:    "folders stay closed when the current page is outside them",
			page:    Page{Name: "changelog.md", Tree: tree, CurrentURL: "/changelog"},
			want:    []string{`<details>`},
			notWant: []string{`<details open>`},
		},
		{
			name: "only folders with a page are links",
			page: Page{Name: "index.md", Tree: tree, CurrentURL: "/"},
			want: []string{
				`<a href="/guides/">guides</a>`,
				`<a href="/recipes">recipes</a>`,
				`<span class="label">notes</span>`,
			},
			notWant: []string{`href="/notes/"`},
		},
		{
			name:    "no tree renders the page without a sidebar",
			page:    Page{Name: "index.md", Source: []byte("# Home")},
			want:    []string{`<main>`, `Home</h1>`},
			notWant: []string{`<nav`},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				out, err := NewRenderer(Assets{}).RenderPage(tt.page)
				if err != nil {
					t.Fatalf("RenderPage: unexpected error: %v", err)
				}
				html := string(out)
				for _, s := range tt.want {
					if !strings.Contains(html, s) {
						t.Errorf("page does not contain %q\n%s", s, html)
					}
				}
				for _, s := range tt.notWant {
					if strings.Contains(html, s) {
						t.Errorf("page should not contain %q\n%s", s, html)
					}
				}
			},
		)
	}
}

func file(data string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(data)} }

// buildTree builds the nav's input with content.Tree, so the tests use the
// same URLs and ordering as a real content directory.
func buildTree(t *testing.T, files fstest.MapFS) *content.Node {
	t.Helper()
	tree, err := content.Tree(files)
	if err != nil {
		t.Fatalf("content.Tree: %v", err)
	}
	return tree
}

// marked lists the items that are current or open, in sidebar order, as
// "url current", "url open" or "url current open".
func marked(items []navItem) []string {
	var out []string
	for _, item := range items {
		s := item.URL
		if item.Current {
			s += " current"
		}
		if item.Open {
			s += " open"
		}
		if s != item.URL {
			out = append(out, s)
		}
		out = append(out, marked(item.Items)...)
	}
	return out
}
