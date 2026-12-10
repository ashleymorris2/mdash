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
		{
			name:  "root index",
			files: fstest.MapFS{"index.md": file("# Home")},
			url:   "/",
			want:  resolution{kind: markdown, name: "index.md"},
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
