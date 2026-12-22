package content

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Type is what a URL path resolves to, the web layer decides how to respond based on the Type it receives.
type Type int

const (
	// Missing means there is nothing to serve: the file doesn't exist, or
	// it exists but isn't served (hidden, reserved, or not an allowed type).
	// The two cases are deliberately the same, so a response never reveals
	// that a private file such as .env exists.
	//
	// It is the zero value, so an unset Resolution is safely Missing.
	Missing Type = iota

	// Page is a markdown file, in File, to render as HTML.
	Page

	// Asset is a file, in File, to serve unchanged: an image a page embeds.
	Asset

	// Redirect sends the client to Location: a directory requested without
	// its trailing slash.
	Redirect
)

func (t Type) String() string {
	switch t {
	case Missing:
		return "missing"
	case Page:
		return "page"
	case Asset:
		return "asset"
	case Redirect:
		return "redirect"
	default:
		return "unknown"
	}
}

// Resolution is the result of Resolve: what a URL path refers to, and the
// file or location that goes with it.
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
	return fmt.Sprintf("{type:%v file:%q location:%q}", r.Type, r.File, r.Location)
}

// Resolve maps a URL path to what should be served from fsys.
//
// Hidden and reserved paths are always Missing. Otherwise an existing
// directory serves its index page, a .md or image path serves that file,
// and any other path is tried as a page with ".md" added, which is what
// gives pages their extensionless URLs ("/guides/setup" → guides/setup.md).
//
// It returns an error only for unexpected filesystem failures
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

// resolveDir resolves a path that names an existing directory.
//
// A directory requested without a trailing slash is redirected to add one,
// so relative links in its index page ("setup", "img/a.png") resolve
// inside the directory rather than beside it. The root is exempt: its URL
// is always "/".
//
// Otherwise it serves the index page findIndex picks, or Missing if there
// is none: mdash doesn't generate directory listings.
func resolveDir(fsys fs.FS, dir, urlPath string) (Resolution, error) {
	index, err := findIndex(fsys, dir)
	if err != nil {
		return Resolution{}, err
	}

	if index == "" {
		note, err := findFolderNote(fsys, dir)
		if err != nil {
			return Resolution{}, err
		}
		if note != "" {
			if strings.HasSuffix(urlPath, "/") {
				return Resolution{Type: Redirect, Location: "/" + dir}, nil
			}
			return Resolution{Type: Page, File: note}, nil
		}
	}

	if dir != "." && !strings.HasSuffix(urlPath, "/") {
		return Resolution{Type: Redirect, Location: urlPath + "/"}, nil
	}

	if index == "" {
		return Resolution{Type: Missing}, nil
	}

	return Resolution{Type: Page, File: index}, nil
}

// resolveFile resolves an extensionless URL path to the page name, which
// is the path with ".md" added. It is Missing if there is no such file, or
// if name is a directory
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
