// Package content decides what a content directory contains and where it
// lives: which files are pages, which URL each is served at (Resolve), and
// how they are grouped for navigation (Tree). It knows nothing about HTTP.
package content

import (
	"errors"
	"io/fs"
	"path"
	"strings"
)

// indexNames are the files that stand in for a directory, in priority order.
var indexNames = []string{"index.md", "README.md", "readme.md"}

// isHidden returns true if name is a hidden file or directory.
// Prevents displaying contents of .git, .env, etc...
func isHidden(name string) bool {
	if name == "." {
		return false
	}

	for elem := range strings.SplitSeq(name, "/") {
		if strings.HasPrefix(elem, ".") {
			return true
		}
	}

	return false
}

// isMarkdown reports whether name is a markdown page. Only the lowercase
// ".md" extension counts, so every page's URL can drop it: the resolver
// adds ".md" back to extensionless paths, which would miss "Notes.MD" on
// a case-sensitive filesystem.
func isMarkdown(name string) bool {
	return path.Ext(name) == ".md"
}

// isReserved reports whether name is a reserved path useable only by mdash
func isReserved(name string) bool {
	return strings.Split(name, "/")[0] == "_mdash"
}

// findIndex returns the path of dir's index page or "" if there is none.
// It is the single rule for which file stands in for a directory, used by
// both the resolver and the sidebar tree.
func findIndex(fsys fs.FS, dir string) (string, error) {
	for _, n := range indexNames {
		name := path.Join(dir, n)
		info, err := fs.Stat(fsys, name)
		if err == nil && !info.IsDir() {
			return name, nil
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
	}

	return "", nil
}
