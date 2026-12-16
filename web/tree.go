package web

import (
	"io/fs"
	"path"
	"strings"
)

// Node is one entry in the file tree: either a directory
// or a markdown page in the content directory.
type Node struct {
	Title string

	// URL is the path the node links to.
	URL string

	// Dir reports whether this node is a directory.
	Dir bool

	// Children holds the directory's visible contents:
	Children []*Node
}

func BuildTree(fsys fs.FS) (*Node, error) {
	root := &Node{URL: "/", Dir: true}
	dirs := map[string]*Node{".": root} // map of directory paths to nodes

	err := fs.WalkDir(
		fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if p == "." || isHidden(p) {
				return nil
			}

			parentNode := dirs[path.Dir(p)]
			newNode := &Node{Title: buildTitle(path.Base(p)), URL: buildURL(p, d.IsDir()), Dir: d.IsDir()}

			if d.IsDir() {
				dirs[p] = newNode
			}

			parentNode.Children = append(parentNode.Children, newNode)

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	// todo prune empty dirs
	// todo sort alphabetically

	return root, nil
}

func buildTitle(s string) string {
	return strings.TrimSuffix(s, ".md")
}

func buildURL(s string, isDir bool) string {
	s = "/" + strings.TrimSuffix(s, ".md")
	if isDir {
		return s + "/"
	}
	return s
}
