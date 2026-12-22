package content

import (
	"testing"
	"testing/fstest"
)

func file(data string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(data)} }

func TestResolve(t *testing.T) {
	type testcase struct {
		name  string
		files fstest.MapFS
		url   string
		want  Resolution
	}

	indexing := []testcase{
		{
			name:  "index.md is served when navigating to /",
			files: fstest.MapFS{"index.md": file("# Home")},
			url:   "/",
			want:  Resolution{Type: Page, File: "index.md"},
		},
		{
			name:  "index.md is preferred over README.md",
			files: fstest.MapFS{"index.md": file(""), "README.md": file("")},
			url:   "/",
			want:  Resolution{Type: Page, File: "index.md"},
		},
		{
			name:  "README.md is preferred over readme.md",
			files: fstest.MapFS{"README.md": file(""), "readme.md": file("")},
			url:   "/",
			want:  Resolution{Type: Page, File: "README.md"},
		},
		{
			name:  "directory named index.md is not used as a default page",
			files: fstest.MapFS{"docs/index.md/x.md": file("")},
			url:   "/docs/",
			want:  Resolution{Type: Missing},
		},
	}

	redirects := []testcase{
		{
			name:  "directory without trailing slash redirects to add one",
			files: fstest.MapFS{"docs/index.md": file("")},
			url:   "/docs",
			want:  Resolution{Type: Redirect, Location: "/docs/"},
		},
		{
			name:  "nested directory without trailing slash redirects to add one",
			files: fstest.MapFS{"guides/setup/index.md": file("")},
			url:   "/guides/setup",
			want:  Resolution{Type: Redirect, Location: "/guides/setup/"},
		},
		{
			name:  "directory without a default page still redirects first",
			files: fstest.MapFS{"docs/a.md": file("")},
			url:   "/docs",
			want:  Resolution{Type: Redirect, Location: "/docs/"},
		},
		{
			name:  "root without a default page is missing",
			files: fstest.MapFS{"a.md": file("")},
			url:   "/",
			want:  Resolution{Type: Missing},
		},
	}

	// "notes.md" beside "notes/" is that folder's page.
	folderNotes := []testcase{
		{
			name:  "folder note is served without a trailing slash",
			files: fstest.MapFS{"notes.md": file(""), "notes/idea.md": file("")},
			url:   "/notes",
			want:  Resolution{Type: Page, File: "notes.md"},
		},
		{
			name:  "folder note with a trailing slash redirects to remove it",
			files: fstest.MapFS{"notes.md": file(""), "notes/idea.md": file("")},
			url:   "/notes/",
			want:  Resolution{Type: Redirect, Location: "/notes"},
		},
		{
			name:  "nested folder note is served",
			files: fstest.MapFS{"a/notes.md": file(""), "a/notes/idea.md": file("")},
			url:   "/a/notes",
			want:  Resolution{Type: Page, File: "a/notes.md"},
		},
		{
			name:  "nested folder note redirects to its full path",
			files: fstest.MapFS{"a/notes.md": file(""), "a/notes/idea.md": file("")},
			url:   "/a/notes/",
			want:  Resolution{Type: Redirect, Location: "/a/notes"},
		},
		{
			name:  "folder note is preferred over an index page inside the folder",
			files: fstest.MapFS{"docs/index.md": file(""), "docs.md": file("")},
			url:   "/docs",
			want:  Resolution{Type: Page, File: "docs.md"},
		},
		{
			name:  "folder with a note and an index page redirects to the note",
			files: fstest.MapFS{"docs/index.md": file(""), "docs.md": file("")},
			url:   "/docs/",
			want:  Resolution{Type: Redirect, Location: "/docs"},
		},
		{
			name:  "index page beside a folder note keeps its own url",
			files: fstest.MapFS{"docs/index.md": file(""), "docs.md": file("")},
			url:   "/docs/index",
			want:  Resolution{Type: Page, File: "docs/index.md"},
		},
		{
			name:  "directory named like a folder note is not used as one",
			files: fstest.MapFS{"notes/idea.md": file(""), "notes.md/x.md": file("")},
			url:   "/notes/",
			want:  Resolution{Type: Missing},
		},
	}

	markdown := []testcase{
		{
			name:  "uppercase .MD extension is not markdown",
			files: fstest.MapFS{"Notes.MD": file("")},
			url:   "/Notes.MD",
			want:  Resolution{Type: Missing},
		},
		{
			name:  "nested extensionless url serves matching .md file",
			files: fstest.MapFS{"guides/setup.md": file("")},
			url:   "/guides/setup",
			want:  Resolution{Type: Page, File: "guides/setup.md"},
		},
		{
			name:  "directory named like a .md file is missing",
			files: fstest.MapFS{"notes.md/x.md": file("")},
			url:   "/notes",
			want:  Resolution{Type: Missing},
		},
		{
			name:  "missing .md url does not try a doubled .md.md extension",
			files: fstest.MapFS{"notes.md.md": file("")},
			url:   "/notes.md",
			want:  Resolution{Type: Missing},
		},
	}

	canonical := []testcase{
		{
			name:  "explicit .md url redirects to drop it",
			files: fstest.MapFS{"a/notes.md": file("")},
			url:   "/a/notes.md",
			want:  Resolution{Type: Redirect, Location: "/a/notes"},
		},
		{
			name:  "page with a trailing slash redirects to remove it",
			files: fstest.MapFS{"notes.md": file("")},
			url:   "/notes/",
			want:  Resolution{Type: Redirect, Location: "/notes"},
		},
		{
			name:  "explicit .md url with a trailing slash redirects once",
			files: fstest.MapFS{"notes.md": file("")},
			url:   "/notes.md/",
			want:  Resolution{Type: Redirect, Location: "/notes"},
		},
		{
			name:  "root index page redirects to /",
			files: fstest.MapFS{"index.md": file("")},
			url:   "/index",
			want:  Resolution{Type: Redirect, Location: "/"},
		},
		{
			name:  "directory index page redirects to its directory",
			files: fstest.MapFS{"docs/index.md": file("")},
			url:   "/docs/index.md",
			want:  Resolution{Type: Redirect, Location: "/docs/"},
		},
		{
			name:  "README standing in for its directory redirects to it",
			files: fstest.MapFS{"docs/README.md": file("")},
			url:   "/docs/README",
			want:  Resolution{Type: Redirect, Location: "/docs/"},
		},
		{
			name:  "README beside index.md keeps its own url",
			files: fstest.MapFS{"docs/index.md": file(""), "docs/README.md": file("")},
			url:   "/docs/README",
			want:  Resolution{Type: Page, File: "docs/README.md"},
		},
		{
			name:  "folder note's .md url redirects to the folder",
			files: fstest.MapFS{"docs.md": file(""), "docs/index.md": file("")},
			url:   "/docs.md",
			want:  Resolution{Type: Redirect, Location: "/docs"},
		},
		{
			name:  "page named like an image keeps its .md",
			files: fstest.MapFS{"logo.png.md": file("")},
			url:   "/logo.png.md",
			want:  Resolution{Type: Page, File: "logo.png.md"},
		},
	}

	other := []testcase{
		{
			name:  "unknown url is missing",
			files: fstest.MapFS{"notes.md": file("")},
			url:   "/nope",
			want:  Resolution{Type: Missing},
		},
		{
			name:  "existing non-markdown file is not rendered",
			files: fstest.MapFS{"LICENSE": file("")},
			url:   "/LICENSE",
			want:  Resolution{Type: Missing},
		},
		{
			name:  "image url is resolved as an asset",
			files: fstest.MapFS{"img/a.png": file("")},
			url:   "/img/a.png",
			want:  Resolution{Type: Asset, File: "img/a.png"},
		},
		{
			name:  "reserved folder is not served",
			files: fstest.MapFS{"img/a.png": file("")},
			url:   "/_mdash/",
			want:  Resolution{Type: Missing},
		},
	}

	testgroups := []struct {
		name  string
		tests []testcase
	}{
		{"index pages", indexing},
		{"trailing-slash redirects", redirects},
		{"folder notes", folderNotes},
		{"markdown files", markdown},
		{"canonical urls", canonical},
		{"non-markdown and missing", other},
	}

	for _, g := range testgroups {
		t.Run(
			g.name, func(t *testing.T) {
				for _, tt := range g.tests {
					t.Run(
						tt.name, func(t *testing.T) {
							got, err := Resolve(tt.files, tt.url)
							if err != nil {
								t.Fatalf("Resolve(%q): unexpected error: %v", tt.url, err)
							}
							if got != tt.want {
								t.Errorf("Resolve(%q)\n got %+v\nwant %+v", tt.url, got, tt.want)
							}
						},
					)
				}
			},
		)
	}
}
