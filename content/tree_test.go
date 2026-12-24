package content

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
)

func TestTree(t *testing.T) {
	type testcase struct {
		name  string
		files fstest.MapFS
		want  *Node
	}

	filtering := []testcase{
		{
			name:  "markdown files at the root become leaves without .md",
			files: fstest.MapFS{"a.md": file(""), "b.md": file("")},
			want: root(
				page("a", "/a"),
				page("b", "/b"),
			),
		},
		{
			name: "hidden files and directories are ignored",
			files: fstest.MapFS{
				".git/config": file(""),
				".notes/x.md": file(""),
				".draft.md":   file(""),
				"a.md":        file(""),
			},
			want: root(
				page("a", "/a"),
			),
		},
		{
			name:  "non-markdown files are ignored",
			files: fstest.MapFS{"a.md": file(""), "logo.png": file(""), "notes.txt": file("")},
			want: root(
				page("a", "/a"),
			),
		},
		{
			name:  "uppercase .MD files are not markdown and are ignored",
			files: fstest.MapFS{"GUIDE.MD": file(""), "a.md": file("")},
			want: root(
				page("a", "/a"),
			),
		},
		{
			name: "reserved _mdash directory is ignored",
			files: fstest.MapFS{
				"_mdash/x.md":   file(""),
				"_mdash.md":     file(""), // only the directory is reserved
				"a/_mdash/y.md": file(""), // only at the root
			},
			want: root(
				dir(
					"a", "/a/",
					dir(
						"_mdash", "/a/_mdash/",
						page("y", "/a/_mdash/y"),
					),
				),
				page("_mdash", "/_mdash.md"), // "/_mdash" is reserved
			),
		},
	}

	indexing := []testcase{
		{
			name:  "root index page is not listed",
			files: fstest.MapFS{"index.md": file(""), "a.md": file("")},
			want: indexed(
				root(
					page("a", "/a"),
				),
			),
		},
		{
			name:  "directory index page is folded into the directory link",
			files: fstest.MapFS{"docs/index.md": file(""), "docs/setup.md": file("")},
			want: root(
				indexed(
					dir(
						"docs", "/docs/",
						page("setup", "/docs/setup"),
					),
				),
			),
		},
		{
			name:  "only the index page findIndex picks is hidden",
			files: fstest.MapFS{"docs/index.md": file(""), "docs/README.md": file("")},
			want: root(
				indexed(
					dir(
						"docs", "/docs/",
						page("README", "/docs/README"),
					),
				),
			),
		},
		{
			name:  "directory containing only an index page is kept",
			files: fstest.MapFS{"docs/index.md": file("")},
			want: root(
				indexed(dir("docs", "/docs/")),
			),
		},
		{
			name: "directory without an index page has no index",
			files: fstest.MapFS{
				"guides/a.md":       file(""),
				"guides/index.md/x": file(""), // a directory, not an index page
			},
			want: root(
				dir(
					"guides", "/guides/",
					page("a", "/guides/a"),
				),
			),
		},
		{
			name: "index-only directory keeps HasIndex when its subdirectories are pruned",
			files: fstest.MapFS{
				"docs/index.md":     file(""),
				"docs/drafts/a.png": file(""),
			},
			want: root(
				indexed(dir("docs", "/docs/")),
			),
		},
	}

	folderNotes := []testcase{
		{
			name:  "folder note is folded into the directory link",
			files: fstest.MapFS{"notes.md": file(""), "notes/idea.md": file("")},
			want: root(
				indexed(
					dir(
						"notes", "/notes",
						page("idea", "/notes/idea"),
					),
				),
			),
		},
		{
			name:  "nested folder note is folded into the directory link",
			files: fstest.MapFS{"a/notes.md": file(""), "a/notes/idea.md": file("")},
			want: root(
				dir(
					"a", "/a/",
					indexed(
						dir(
							"notes", "/a/notes",
							page("idea", "/a/notes/idea"),
						),
					),
				),
			),
		},
		{
			name: "folder note is preferred over an index page, which is listed",
			files: fstest.MapFS{
				"docs.md":       file(""),
				"docs/index.md": file(""),
				"docs/setup.md": file(""),
			},
			want: root(
				indexed(
					dir(
						"docs", "/docs",
						page("index", "/docs/index"),
						page("setup", "/docs/setup"),
					),
				),
			),
		},
		{
			name:  "folder with a note but no pages is kept",
			files: fstest.MapFS{"pics.md": file(""), "pics/a.png": file("")},
			want: root(
				indexed(dir("pics", "/pics")),
			),
		},
		{
			name:  "directory named like a folder note is not used as one",
			files: fstest.MapFS{"notes/idea.md": file(""), "notes.md/x.md": file("")},
			want: root(
				dir(
					"notes", "/notes/",
					page("idea", "/notes/idea"),
				),
				dir(
					"notes.md", "/notes.md/",
					page("x", "/notes.md/x"),
				),
			),
		},
	}

	directories := []testcase{
		{
			name:  "nested directories get trailing-slash URLs",
			files: fstest.MapFS{"a/b/c.md": file("")},
			want: root(
				dir(
					"a", "/a/",
					dir(
						"b", "/a/b/",
						page("c", "/a/b/c"),
					),
				),
			),
		},
		{
			name:  "directory named like a markdown file keeps its .md",
			files: fstest.MapFS{"notes.md/x.md": file("")},
			want: root(
				dir(
					"notes.md", "/notes.md/",
					page("x", "/notes.md/x"),
				),
			),
		},
	}

	pruning := []testcase{
		{
			name:  "empty directories are pruned",
			files: fstest.MapFS{"a.md": file(""), "empty": &fstest.MapFile{Mode: fs.ModeDir}},
			want: root(
				page("a", "/a"),
			),
		},
		{
			name:  "directories containing no markdown are pruned",
			files: fstest.MapFS{"a.md": file(""), "imgs/logo.png": file("")},
			want: root(
				page("a", "/a"),
			),
		},
	}

	ordering := []testcase{
		{
			name: "entries are sorted alphabetically, ignoring case",
			files: fstest.MapFS{
				"b.md":     file(""),
				"Z.md":     file(""),
				"a.md":     file(""),
				"dir/B.md": file(""),
				"dir/a.md": file(""),
			},
			want: root(
				dir(
					"dir", "/dir/",
					page("a", "/dir/a"),
					page("B", "/dir/B"),
				),
				page("a", "/a"),
				page("b", "/b"),
				page("Z", "/Z"),
			),
		},
	}

	testgroups := []struct {
		name  string
		tests []testcase
	}{
		{"filtering", filtering},
		{"index pages", indexing},
		{"folder notes", folderNotes},
		{"directories", directories},
		{"pruning", pruning},
		{"ordering", ordering},
	}

	for _, g := range testgroups {
		t.Run(
			g.name, func(t *testing.T) {
				for _, tt := range g.tests {
					t.Run(
						tt.name, func(t *testing.T) {
							got, err := Tree(tt.files)
							if err != nil {
								t.Fatalf("Tree: unexpected error: %v", err)
							}
							if !reflect.DeepEqual(got, tt.want) {
								t.Errorf("Tree\ngot:\n%s\nwant:\n%s", dumpTree(got), dumpTree(tt.want))
							}
						},
					)
				}
			},
		)
	}
}

// TestTreeLinksResolve checks that the sidebar and the resolver agree: every
// entry the sidebar links must be served at that URL, without a redirect.
func TestTreeLinksResolve(t *testing.T) {
	files := fstest.MapFS{
		"index.md":         file(""),
		"README.md":        file(""),
		"a.md":             file(""),
		"_mdash.md":        file(""),
		"logo.png.md":      file(""),
		"x.md.md":          file(""),
		"indexed/index.md": file(""),
		"readme/README.md": file(""),
		"plain/a.md":       file(""),
		"note.md":          file(""),
		"note/a.md":        file(""),
		"both.md":          file(""),
		"both/index.md":    file(""),
		"pic.png.md":       file(""),
		"pic.png/a.md":     file(""),
	}
	tree, err := Tree(files)
	if err != nil {
		t.Fatalf("Tree: unexpected error: %v", err)
	}

	served := map[string]bool{}
	var walk func(n *Node)
	walk = func(n *Node) {
		if !n.IsDir || n.HasIndex {
			got, err := Resolve(files, n.URL)
			if err != nil {
				t.Fatalf("Resolve(%q): unexpected error: %v", n.URL, err)
			}
			if got.Type != Page {
				t.Errorf("sidebar links to %q, but Resolve returns %v", n.URL, got)
			}
			served[got.File] = true
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(tree)

	for name := range files {
		if !served[name] {
			t.Errorf("%s can't be reached from the sidebar", name)
		}
	}
}

func TestTreeSkipsUnreadableFolders(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test: unreadable folders are not supported on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("skipping test: running as root - all folders are readable")
	}

	tests := []struct {
		name string
		mode fs.FileMode
	}{
		{"no access", 0o000},
		{"readable - can list but not access", 0o444},    // r--r--r--
		{"execute - can open files but not list", 0o111}, // --x--x--x
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				notes := t.TempDir()
				locked := filepath.Join(notes, "locked")
				if err := os.Mkdir(locked, 0o755); err != nil {
					t.Fatal(err)
				}
				writePage(t, notes, "a.md")
				writePage(t, locked, "secret.md")
				if err := os.Chmod(locked, tt.mode); err != nil {
					t.Fatal(err)
				}

				t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
				got, err := Tree(os.DirFS(notes))
				if err != nil {
					t.Fatal(err)
				}
				want := root(page("a", "/a"))
				if dumpTree(got) != dumpTree(want) {
					t.Errorf("got:\n%s\nwant:\n%s", dumpTree(got), dumpTree(want))
				}
			},
		)
	}
}

func root(children ...*Node) *Node {
	return &Node{URL: "/", IsDir: true, Children: children}
}

func dir(title, url string, children ...*Node) *Node {
	return &Node{Title: title, URL: url, IsDir: true, Children: children}
}

func page(title, url string) *Node {
	return &Node{Title: title, URL: url}
}

// indexed marks a directory node as having an index page.
func indexed(n *Node) *Node {
	n.HasIndex = true
	return n
}

func dumpTree(n *Node) string {
	var b strings.Builder
	var walk func(n *Node, depth int)
	walk = func(n *Node, depth int) {

		title := ""
		if n.Title != "" {
			title = fmt.Sprintf("Title: %s, ", n.Title)
		}

		index := ""
		if n.HasIndex {
			index = ", HasIndex"
		}

		_, _ = fmt.Fprintf(&b, "%s{%sURL: %s%s}\n", strings.Repeat("    ", depth), title, n.URL, index)
		for _, c := range n.Children {
			walk(c, depth+1)
		}
	}
	walk(n, 0)
	return b.String()
}
