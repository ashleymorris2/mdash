// Package content decides what a content directory contains and where it
// lives: which files are pages, which URL each is served at (Resolve), and
// how they are grouped for navigation (Tree). It knows nothing about HTTP.
package content

import (
	"errors"
	"io/fs"
	"mdash/internal/set"
	"path"
	"strings"
)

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

// allowedExtensions are the non-markdown files served as-is: the images a document
// can embed. Everything else in the content directory stays private.
var allowedExtensions = set.New(
	".png", ".jpg", ".jpeg", ".gif",
	".svg", ".webp", ".avif", ".ico",
)

// isAsset reports whether name has one of the allowed image extensions.
// Unlike isMarkdown it ignores case, so "photo.JPG" is served: asset URLs
// always keep their extension, so case never has to be guessed back.
func isAsset(name string) bool {
	return allowedExtensions.Has(strings.ToLower(path.Ext(name)))
}

// indexNames are the files inside a directory that can be its page, in
// priority order.
var indexNames = []string{"index.md", "README.md", "readme.md"}

// findDirPage returns the page that stands in for dir: its folder note if
// it has one, otherwise its index page, or "" if it has neither. It is the
// single rule for this, used by both the resolver and the sidebar tree.
func findDirPage(fsys fs.FS, dir string) (string, error) {
	note, err := findFolderNote(fsys, dir)
	if err != nil || note != "" {
		return note, err
	}
	return findIndex(fsys, dir)
}

// findIndex returns the path of the index page inside dir, or "" if there
// is none.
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

// findFolderNote returns the page beside dir that shares its name
// ("notes.md" for "notes"), or "" if there is none.
func findFolderNote(fsys fs.FS, dir string) (string, error) {
	if dir == "." {
		return "", nil
	}
	name := dir + ".md"
	info, err := fs.Stat(fsys, name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", nil
	case err != nil:
		return "", err
	case info.IsDir():
		return "", nil
	}
	return name, nil
}

// canonicalURL returns the one URL that file, a markdown page, is served at.
// A page that stands in for its directory from inside it uses the
// directory's URL ("docs/index.md" → "/docs/"). Any other page uses its own.
func canonicalURL(fsys fs.FS, file string) (string, error) {
	dir := path.Dir(file)
	dirPage, err := findDirPage(fsys, dir)
	if err != nil {
		return "", err
	}
	if dirPage == file {
		return dirURL(dir), nil
	}
	return pageURL(file), nil
}

// dirURL returns the URL of a directory. It always ends in a slash, so
// relative links in its index page ("setup", "img/a.png") resolve inside the
// directory rather than beside it.
func dirURL(dir string) string {
	if dir == "." {
		return "/"
	}
	return "/" + dir + "/"
}

// pageURL returns the URL of a markdown file that isn't an index page: its
// path without ".md". The extension is kept when the shorter path would mean
// something else to Resolve, such as an image for "logo.png.md".
func pageURL(file string) string {
	name := strings.TrimSuffix(file, ".md")
	if isMarkdown(name) || isAsset(name) || isReserved(name) {
		return "/" + file
	}
	return "/" + name
}
