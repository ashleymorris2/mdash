package content

import (
	"errors"
	"fmt"
	"io/fs"
	"mdash/internal/set"
	"path"
	"strings"
)

type Type int

const (
	Missing  Type = iota
	Page          // render File as a markdown page
	Asset         // serve File as-is via the file server
	Redirect      // send the client to Location (adds a trailing slash)
)

func (k Type) String() string {
	switch k {
	case Missing:
		return "missing"
	case Page:
		return "renderMarkdown"
	case Asset:
		return "asset"
	case Redirect:
		return "redirect"
	default:
		return "unknown"
	}
}

type Resolution struct {
	Type Type

	// File is the path within the content FS (e.g. "docs/README.md").
	//
	// Set when Type is Page or Asset.
	File string

	// Location is the URL path to redirect to (e.g. "/docs/").
	//
	// Set when Type is Redirect.
	Location string
}

func (r Resolution) String() string {
	return fmt.Sprintf("{kind:%v name:%q target:%q}", r.Type, r.File, r.Location)
}

// Resolve maps a URL path to what should be served from fsys.
// It returns an error only for unexpected filesystem failures (→ 500).
func Resolve(fsys fs.FS, urlPath string) (Resolution, error) {
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if name == "" {
		name = "."
	}

	if isHidden(name) {
		return Resolution{Type: Missing}, nil
	}

	if isReserved(name) {
		return Resolution{Type: Missing}, nil
	}

	info, err := fs.Stat(fsys, name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Resolution{}, err
	}

	exists := err == nil

	switch {
	case exists && info.IsDir():
		return resolveDir(fsys, name, urlPath)
	case isMarkdown(name):
		if !exists {
			return Resolution{Type: Missing}, nil
		}
		return Resolution{Type: Page, File: name}, nil
	case isAsset(name):
		if !exists {
			return Resolution{Type: Missing}, nil
		}
		return Resolution{Type: Asset, File: name}, nil
	default:
		return resolveFile(fsys, name+".md")
	}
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

func resolveDir(fsys fs.FS, dir, urlPath string) (Resolution, error) {
	if dir != "." && !strings.HasSuffix(urlPath, "/") {
		return Resolution{Type: Redirect, Location: urlPath + "/"}, nil
	}
	index, err := findIndex(fsys, dir)
	if err != nil {
		return Resolution{}, err
	}
	if index == "" {
		return Resolution{Type: Missing}, nil
	}
	return Resolution{Type: Page, File: index}, nil
}

func resolveFile(fsys fs.FS, name string) (Resolution, error) {
	info, err := fs.Stat(fsys, name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Resolution{Type: Missing}, nil
	case err != nil:
		return Resolution{}, err
	case info.IsDir():
		return Resolution{Type: Missing}, nil
	default:
		return Resolution{Type: Page, File: name}, nil
	}
}
