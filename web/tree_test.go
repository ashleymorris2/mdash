package web

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func TestBuildTree(t *testing.T) {
	tests := []struct {
		name  string
		files fstest.MapFS
		want  *Node
	}{
		{
			name:  "markdown files at the root become leaves without .md",
			files: fstest.MapFS{"a.md": file(""), "b.md": file("")},
			want: &Node{
				URL: "/",
				Dir: true,
				Children: []*Node{
					{Title: "a", URL: "/a"},
					{Title: "b", URL: "/b"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got, err := BuildTree(tt.files)
				if err != nil {
					t.Fatalf("BuildTree: unexpected error: %v", err)
				}
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("BuildTree\n got %+v\nwant %+v", dumpTree(got), dumpTree(tt.want))
				}
			},
		)
	}
}

func dumpTree(n *Node) string {
	var b strings.Builder
	var walk func(n *Node, depth int)
	walk = func(n *Node, depth int) {
		_, _ = fmt.Fprintf(&b, "%s%s %s\n", strings.Repeat("  ", depth), n.Title, n.URL)
		for _, c := range n.Children {
			walk(c, depth+1)
		}
	}
	walk(n, 0)
	return b.String()
}
