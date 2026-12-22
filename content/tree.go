package content

import (
	"cmp"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// Node is one entry in the file tree: either a directory
// or a markdown page in the content directory.
type Node struct {
	Title string

	// URL is the path the node links to. It is decoded, like the path given
	// to Resolve, so it must be escaped before it is written into a link.
	URL string

	// IsDir reports whether this node is a directory.
	IsDir bool

	// HasIndex reports whether a directory's URL serves a page: its folder
	// note or index file, as chosen by findDirPage. Directories without one
	// are shown as labels, not links. Always false for pages.
	HasIndex bool

	// Children holds a directory's visible entries, sorted. Nil for pages.
	Children []*Node
}

func Tree(fsys fs.FS) (*Node, error) {
	root := &Node{URL: "/", IsDir: true}

	// map of directory paths to nodes
	dirs := map[string]*Node{".": root}

	// indexes holds the page standing in for each directory visited so far. It
	// is reached through the directory's own entry, so it isn't listed as a page.
	indexes := map[string]bool{}

	// The walk never visits "." itself, so check the root's index up front.
	if err := markIndex(fsys, ".", root, indexes); err != nil {
		return nil, err
	}

	err := fs.WalkDir(
		fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			// root node has already been added to the tree so skip it
			if p == "." {
				return nil
			}

			// true when p is a hidden file or directory
			hidden := isHidden(p)

			// cache directory status
			isDir := d.IsDir()

			// true if p is a file that isn't markdown
			notMarkdown := !isDir && !isMarkdown(p)

			switch {
			case isDir && (hidden || isReserved(p)):
				// hidden directories, and the _mdash directory the resolver
				// refuses to serve, are skipped from traversing
				return fs.SkipDir
			case hidden || notMarkdown:
				// skip all hidden or non-markdown files
				return nil
			case !isDir && indexes[p]:
				// a directory's page is reached through the directory
				return nil
			}

			parentNode := dirs[path.Dir(p)]
			node := &Node{
				Title: buildTitle(path.Base(p), isDir),
				URL:   pageURL(p),
				IsDir: isDir,
			}

			if isDir {
				node.URL = dirURL(p)
				dirs[p] = node
				if err := markIndex(fsys, p, node, indexes); err != nil {
					return err
				}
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

// markIndex looks up the page that stands in for dir with findDirPage, the
// same rule the resolver uses.
//
// If there is one, it sets node.HasIndex and adds the file to the indexes map
// so the walk doesn't also list it as a page. This relies on the walk visiting
// "notes" before its folder note, "notes.md".
func markIndex(fsys fs.FS, dir string, node *Node, indexes map[string]bool) error {
	page, err := findDirPage(fsys, dir)
	if err != nil || page == "" {
		return err
	}
	node.HasIndex = true
	indexes[page] = true

	// A folder note sits beside dir, so it has a page's URL, not a directory's.
	if path.Dir(page) != dir {
		node.URL = pageURL(page)
	}
	return nil
}

func buildTitle(s string, isDir bool) string {
	if isDir {
		return s
	}
	return strings.TrimSuffix(s, ".md")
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

	slices.SortFunc(n.Children, byTitle)
}

func isEmptyDir(node *Node) bool {
	return node.IsDir && len(node.Children) == 0 && !node.HasIndex
}

func byTitle(a *Node, b *Node) int {
	if a.IsDir && !b.IsDir {
		return -1
	}
	if !a.IsDir && b.IsDir {
		return 1
	}

	// sort by title case-insensitive first, then fallback to case-sensitive if they match
	return cmp.Or(
		strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)),
		strings.Compare(a.Title, b.Title),
	)
}
