package web

import (
	"io/fs"
	"path"
	"slices"
	"strings"
)

// Node is one entry in the file tree: either a directory
// or a markdown page in the content directory.
type Node struct {
	Title string

	// URL is the path the node links to.
	URL string

	// IsDir reports whether this node is a directory.
	IsDir bool

	// Children holds the directory's visible contents:
	Children []*Node
}

func BuildTree(fsys fs.FS) (*Node, error) {
	root := &Node{URL: "/", IsDir: true}
	dirs := map[string]*Node{".": root} // map of directory paths to nodes

	err := fs.WalkDir(
		fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			// root node has already been added to the tree so skip it
			if p == "." {
				return nil
			}

			// applies to files and directories
			hidden := isHidden(p)

			// cache directory status
			isDir := d.IsDir()

			// p is a file that isn't markdown
			notMarkdown := !isDir && !isMarkdown(p)

			switch {
			case hidden && isDir:
				// hidden directories are skipped from traversing
				return fs.SkipDir
			case hidden || notMarkdown:
				// also skip all hidden and non-markdown files
				return nil
			}

			parentNode := dirs[path.Dir(p)]
			node := &Node{
				Title: buildTitle(path.Base(p), isDir),
				URL:   buildURL(p, isDir),
				IsDir: isDir,
			}

			if isDir {
				dirs[p] = node
			}

			parentNode.Children = append(parentNode.Children, node)

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	finish(root)

	return root, nil
}

func buildTitle(s string, isDir bool) string {
	if isDir {
		return s
	}
	return strings.TrimSuffix(s, ".md")
}

func buildURL(s string, isDir bool) string {
	s = "/" + s
	if isDir {
		return s + "/"
	}
	s = strings.TrimSuffix(s, ".md")
	return s
}

// finish recursively traverses the tree and performs cleanup and sorting
func finish(n *Node) {
	for _, c := range n.Children {
		finish(c)
	}

	// remove empty children
	n.Children = slices.DeleteFunc(n.Children, isEmptyDir)
	if len(n.Children) == 0 {
		n.Children = nil
	}

	// todo sort alphabetically
	slices.SortFunc(n.Children, byTitle)
}

func byTitle(a *Node, b *Node) int {
	if a.IsDir && !b.IsDir {
		return -1
	}
	if !a.IsDir && b.IsDir {
		return 1
	}
	return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
}

func isEmptyDir(node *Node) bool {
	return node.IsDir && len(node.Children) == 0
}
