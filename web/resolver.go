package web

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
)

type kind int

const (
	missing  kind = iota
	markdown      // render name as markdown
	asset         // serve name as-is via the file server
	redirect      // send the client to target (adds a trailing slash)
)

func (k kind) String() string {
	switch k {
	case missing:
		return "missing"
	case markdown:
		return "markdown"
	case asset:
		return "asset"
	case redirect:
		return "redirect"
	default:
		return "unknown"
	}
}

type resolution struct {
	kind   kind
	name   string // fs path, for markdown and asset
	target string // URL path, for redirect
}

func (r resolution) String() string {
	return fmt.Sprintf("{kind:%v name:%q target:%q}", r.kind, r.name, r.target)
}

// resolve maps a URL path to what should be served from fsys.
// It returns an error only for unexpected filesystem failures (→ 500).
func resolve(fsys fs.FS, urlPath string) (resolution, error) {
	name := strings.TrimPrefix(path.Clean("/"+urlPath), "/")
	if name == "" {
		name = "."
	}

	if isHidden(name) {
		return resolution{kind: missing, name: name}, nil
	}

	return resolution{}, nil
}

func isHidden(name string) bool {
	if name == "." {
		return false
	}

	for _, elem := range strings.Split(name, "/") {
		if strings.HasPrefix(elem, ".") {
			return true
		}
	}

	return false
}
