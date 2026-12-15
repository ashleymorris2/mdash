package styles

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed *.css
var FS embed.FS

const Default = "default"

// Names returns the names of the embedded stylesheets, without the ".css"
// extension, in sorted order.
func Names() []string {
	files, err := fs.Glob(FS, "*.css")
	if err != nil {
		// Glob only fails on a malformed pattern, and ours is a constant.
		panic(err)
	}

	names := make([]string, 0, len(files))
	for _, file := range files {
		names = append(names, strings.TrimSuffix(file, ".css"))
	}

	return names
}

// Exists reports whether name is an embedded stylesheet.
func Exists(name string) bool {
	info, err := fs.Stat(FS, name+".css")
	return err == nil && !info.IsDir()
}
