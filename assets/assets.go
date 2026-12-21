// Package assets holds mdash's own static files, embedded in the binary:
//
//   - base.css: layout, the light/dark mechanism and mdash's own UI. Always
//     loaded. It takes every color, font and size from CSS custom properties
//     (--bg, --fg, ...), which the selected style defines.
//   - styles/<name>.css: the selectable styles ("themes"). Each defines the
//     custom properties base.css uses, and may restyle anything else.
//   - js/: page scripts
package assets

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed base.css layout.css styles js
var FS embed.FS

const Default = "default"

// StyleNames returns the names of the embedded stylesheets, without the ".css"
// extension, in sorted order.
func StyleNames() []string {
	files, err := fs.Glob(FS, "styles/*.css")
	if err != nil {
		// Glob only fails on a malformed pattern, and ours is a constant.
		panic(err)
	}

	names := make([]string, 0, len(files))
	for _, file := range files {
		name := strings.TrimPrefix(file, "styles/")
		names = append(names, strings.TrimSuffix(name, ".css"))
	}

	return names
}

// StyleExists reports whether name is an embedded stylesheet name.
func StyleExists(name string) bool {
	info, err := fs.Stat(FS, "styles/"+name+".css")
	return err == nil && !info.IsDir()
}
