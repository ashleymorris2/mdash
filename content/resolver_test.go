package content

import (
	"testing"
	"testing/fstest"
)

func file(data string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(data)} }

func TestResolve(t *testing.T) {
	tests := []struct {
		name  string
		files fstest.MapFS
		url   string
		want  Resolution
	}{
		// --- default page priority ---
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

		// --- trailing-slash redirects ---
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
			name:  "directory is preferred over sibling .md file",
			files: fstest.MapFS{"docs/index.md": file(""), "docs.md": file("")},
			url:   "/docs",
			want:  Resolution{Type: Redirect, Location: "/docs/"},
		},

		// --- markdown files ---
		{
			name:  "explicit .md url serves the file",
			files: fstest.MapFS{"notes.md": file("")},
			url:   "/notes.md",
			want:  Resolution{Type: Page, File: "notes.md"},
		},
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

		// --- non-markdown and missing ---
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

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got, err := Resolve(tt.files, tt.url)
				if err != nil {
					t.Fatalf("resolve(%q): unexpected error: %v", tt.url, err)
				}
				if got != tt.want {
					t.Errorf("resolve(%q)\n got %+v\nwant %+v", tt.url, got, tt.want)
				}
			},
		)
	}
}
