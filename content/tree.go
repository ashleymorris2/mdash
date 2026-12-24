package content

import (
	"cmp"
	"errors"
	"io/fs"
	"log/slog"
	"path"
	"slices"
	"strings"
	"time"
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

// Tree walks fsys and returns its content tree.
func Tree(fsys fs.FS) (*Node, error) {
	tree, _, err := buildTree(fsys)
	return tree, err
}

// buildTree returns the content tree, and the modification time of every
// directory it walked.
func buildTree(fsys fs.FS) (*Node, map[string]time.Time, error) {
	root := &Node{URL: "/", IsDir: true}

	dirs := map[string]*Node{".": root}

	// indexes holds the page standing in for each directory visited so far. It
	// is reached through the directory's own entry, so it isn't listed as a page.
	indexes := map[string]bool{}

	// modTimes holds when each directory walked was last modified.
	modTimes := map[string]time.Time{}

	err := fs.WalkDir(
		fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return skipUnreadable(p, err)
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

			// Record the time before looking inside the directory, so a change
			// made during the walk is noticed by the next check.
			if isDir {
				info, err := d.Info()
				if err != nil {
					return err
				}
				modTimes[p] = info.ModTime()
			}

			// the root already has a node, so it only needs its index
			if p == "." {
				return markIndex(fsys, ".", root, indexes)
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
					return skipUnreadable(p, err)
				}
			}
			parentNode.Children = append(parentNode.Children, node)
			return nil
		},
	)

	if err != nil {
		return nil, nil, err
	}

	finish(root)

	return root, modTimes, nil
}

// skipUnreadable skips directories that are unreadable due to permissions.
func skipUnreadable(p string, err error) error {
	if p == "." || !errors.Is(err, fs.ErrPermission) {
		return err
	}
	slog.Error("skipping unreadable directory", "path", p, "error", err)
	return fs.SkipDir
}

// markIndex records the page that stands in for dir, using the same
// findDirPage rule as the resolver.
//
// If one exists, the directory links to it and the page is added to indexes so
// the walk doesn't list it twice.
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
	n.Children = slices.DeleteFunc(
		n.Children, func(node *Node) bool {
			return node.IsDir && len(node.Children) == 0 && !node.HasIndex
		},
	)

	if len(n.Children) == 0 {
		n.Children = nil
	}

	// sort directories first, then alphabetically
	slices.SortFunc(
		n.Children, func(a, b *Node) int {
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
		},
	)
}
