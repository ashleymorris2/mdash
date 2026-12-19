package web

import (
	"errors"
	"fmt"
	"io/fs"
	"mdash/internal/set"
	"path"
	"strings"
)

type action int

const (
	missing        action = iota
	renderMarkdown        // render name as renderMarkdown
	asset                 // serve name as-is via the file server
	redirect              // send the client to target (adds a trailing slash)
)

func (k action) String() string {
	switch k {
	case missing:
		return "missing"
	case renderMarkdown:
		return "renderMarkdown"
	case asset:
		return "asset"
	case redirect:
		return "redirect"
	default:
		return "unknown"
	}
}

type resolution struct {
	action action

	// file is the path within the content FS (e.g. "docs/README.md").
	//
	// Set when action is renderMarkdown or asset.
	file string

	// location is the URL path to redirect to (e.g. "/docs/").
	//
	// Set when action is redirect.
	location string
}

func (r resolution) String() string {
	return fmt.Sprintf("{kind:%v name:%q target:%q}", r.action, r.file, r.location)
}

// indexNames are the files that stand in for a directory, in priority order.
var indexNames = []string{"index.md", "README.md", "readme.md"}

// resolve maps a URL path to what should be served from fsys.
// It returns an error only for unexpected filesystem failures (→ 500).
func resolve(fsys fs.FS, urlPath string) (resolution, error) {
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if name == "" {
		name = "."
	}

	if isHidden(name) {
		return resolution{action: missing}, nil
	}

	if isReserved(name) {
		return resolution{action: missing}, nil
	}

	info, err := fs.Stat(fsys, name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return resolution{}, err
	}

	exists := err == nil

	switch {
	case exists && info.IsDir():
		return resolveDir(fsys, name, urlPath)
	case isMarkdown(name):
		if !exists {
			return resolution{action: missing}, nil
		}
		return resolution{action: renderMarkdown, file: name}, nil
	case isAsset(name):
		if !exists {
			return resolution{action: missing}, nil
		}
		return resolution{action: asset, file: name}, nil
	default:
		return resolveFile(fsys, name+".md")
	}
}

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

func isReserved(name string) bool {
	return strings.Split(name, "/")[0] == "_mdash"
}

// isMarkdown reports whether name is a markdown page. Only the lowercase
// ".md" extension counts, so every page's URL can drop it: the resolver
// adds ".md" back to extensionless paths, which would miss "Notes.MD" on
// a case-sensitive filesystem.
func isMarkdown(name string) bool {
	return path.Ext(name) == ".md"
}

// allowedExts are the non-markdown files served as-is: the images a document
// can embed. Everything else in the content directory stays private.
var allowedExts = set.New(
	".png", ".jpg", ".jpeg", ".gif",
	".svg", ".webp", ".avif", ".ico",
)

func isAsset(name string) bool {
	return allowedExts.Has(strings.ToLower(path.Ext(name)))
}

func resolveDir(fsys fs.FS, dir, urlPath string) (resolution, error) {
	if dir != "." && !strings.HasSuffix(urlPath, "/") {
		return resolution{action: redirect, location: urlPath + "/"}, nil
	}
	index, err := findIndex(fsys, dir)
	if err != nil {
		return resolution{}, err
	}
	if index == "" {
		return resolution{action: missing}, nil
	}
	return resolution{action: renderMarkdown, file: index}, nil
}

func resolveFile(fsys fs.FS, name string) (resolution, error) {
	info, err := fs.Stat(fsys, name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return resolution{action: missing}, nil
	case err != nil:
		return resolution{}, err
	case info.IsDir():
		return resolution{action: missing}, nil
	default:
		return resolution{action: renderMarkdown, file: name}, nil
	}
}

// findIndex returns the path of dir's index page or "" if there is none.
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
