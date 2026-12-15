package web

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
		want  resolution
	}{
		// --- default page priority ---
		{
			name:  "index.md is served when navigating to /",
			files: fstest.MapFS{"index.md": file("# Home")},
			url:   "/",
			want:  resolution{action: renderMarkdown, file: "index.md"},
		},
		{
			name:  "index.md is preferred over README.md",
			files: fstest.MapFS{"index.md": file(""), "README.md": file("")},
			url:   "/",
			want:  resolution{action: renderMarkdown, file: "index.md"},
		},
		{
			name:  "README.md is preferred over readme.md",
			files: fstest.MapFS{"README.md": file(""), "readme.md": file("")},
			url:   "/",
			want:  resolution{action: renderMarkdown, file: "README.md"},
		},
		{
			name:  "directory named index.md is not used as a default page",
			files: fstest.MapFS{"docs/index.md/x.md": file("")},
			url:   "/docs/",
			want:  resolution{action: missing},
		},

		// --- trailing-slash redirects ---
		{
			name:  "directory without trailing slash redirects to add one",
			files: fstest.MapFS{"docs/index.md": file("")},
			url:   "/docs",
			want:  resolution{action: redirect, location: "/docs/"},
		},
		{
			name:  "nested directory without trailing slash redirects to add one",
			files: fstest.MapFS{"guides/setup/index.md": file("")},
			url:   "/guides/setup",
			want:  resolution{action: redirect, location: "/guides/setup/"},
		},
		{
			name:  "directory without a default page still redirects first",
			files: fstest.MapFS{"docs/a.md": file("")},
			url:   "/docs",
			want:  resolution{action: redirect, location: "/docs/"},
		},
		{
			name:  "directory is preferred over sibling .md file",
			files: fstest.MapFS{"docs/index.md": file(""), "docs.md": file("")},
			url:   "/docs",
			want:  resolution{action: redirect, location: "/docs/"},
		},

		// --- markdown files ---
		{
			name:  "explicit .md url serves the file",
			files: fstest.MapFS{"notes.md": file("")},
			url:   "/notes.md",
			want:  resolution{action: renderMarkdown, file: "notes.md"},
		},
		{
			name:  "uppercase .MD extension serves the file",
			files: fstest.MapFS{"Notes.MD": file("")},
			url:   "/Notes.MD",
			want:  resolution{action: renderMarkdown, file: "Notes.MD"},
		},
		{
			name:  "nested extensionless url serves matching .md file",
			files: fstest.MapFS{"guides/setup.md": file("")},
			url:   "/guides/setup",
			want:  resolution{action: renderMarkdown, file: "guides/setup.md"},
		},
		{
			name:  "directory named like a .md file is missing",
			files: fstest.MapFS{"notes.md/x.md": file("")},
			url:   "/notes",
			want:  resolution{action: missing},
		},
		{
			name:  "missing .md url does not try a doubled .md.md extension",
			files: fstest.MapFS{"notes.md.md": file("")},
			url:   "/notes.md",
			want:  resolution{action: missing},
		},

		// --- non-markdown and missing ---
		{
			name:  "unknown url is missing",
			files: fstest.MapFS{"notes.md": file("")},
			url:   "/nope",
			want:  resolution{action: missing},
		},
		{
			name:  "existing non-markdown file is not rendered",
			files: fstest.MapFS{"LICENSE": file("")},
			url:   "/LICENSE",
			want:  resolution{action: missing},
		},
		{
			name:  "image url is resolved as an asset",
			files: fstest.MapFS{"img/a.png": file("")},
			url:   "/img/a.png",
			want:  resolution{action: asset, file: "img/a.png"},
		},
		{
			name:  "reserved folder is not served",
			files: fstest.MapFS{"img/a.png": file("")},
			url:   "/_mdash/",
			want:  resolution{action: missing},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got, err := resolve(tt.files, tt.url)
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
