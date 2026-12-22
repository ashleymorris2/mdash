package templates

import (
	"mdash/content"
	"net/url"
)

type navView struct {
	Items []navItem
}

type navItem struct {
	*content.Node
	Current bool
	Open    bool
	Items   []navItem
}

// Href is the item's URL escaped for use in a link. html/template can't do
// this itself: it can't tell a "?" or "#" in a filename from a delimiter.
func (i navItem) Href() string {
	return (&url.URL{Path: i.URL}).EscapedPath()
}

func buildNavView(tree *content.Node, current string) *navView {
	if tree == nil {
		return nil
	}
	items, _ := buildNavItems(tree.Children, current)
	return &navView{Items: items}
}

// buildNavItems wraps one level of nodes and recurses into directories.
// It reports whether the current page is among nodes or anywhere below them,
// so the caller can mark its own directory open.
func buildNavItems(nodes []*content.Node, current string) ([]navItem, bool) {
	if len(nodes) == 0 {
		return nil, false
	}

	items := make([]navItem, len(nodes))
	found := false
	for i, node := range nodes {
		isCurrent := node.URL == current

		var children []navItem
		var inside bool
		if node.IsDir {
			children, inside = buildNavItems(node.Children, current)
		}

		items[i] = navItem{
			Node:    node,
			Current: isCurrent,
			Open:    inside || (node.IsDir && isCurrent),
			Items:   children,
		}
		found = found || isCurrent || inside
	}
	return items, found
}
