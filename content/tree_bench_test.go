package content

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// BenchmarkTree measures Tree against generated folders of increasing size.
// The time per op should grow roughly linearly with the number of files.
//
//	go test ./content/ -bench Tree -benchmem -run '^$'
func BenchmarkTree(b *testing.B) {
	for _, n := range []int{100, 1_000, 10_000} {
		b.Run(
			fmt.Sprintf("files=%d", n), func(b *testing.B) {
				dir := b.TempDir()
				writeTree(b, dir, n) // setup before b.Loop isn't timed
				fsys := os.DirFS(dir)

				for b.Loop() {
					if _, err := Tree(fsys); err != nil {
						b.Fatal(err)
					}
				}
			},
		)
	}
}

// BenchmarkTreeReal measures Tree against a real folder named by the
// MDASH_BENCH_DIR environment variable, and is skipped when it isn't set.
//
//	MDASH_BENCH_DIR=~/notes go test ./content/ -bench TreeReal -benchmem -run '^$'
func BenchmarkTreeReal(b *testing.B) {
	dir := os.Getenv("MDASH_BENCH_DIR")
	if dir == "" {
		b.Skip("set MDASH_BENCH_DIR to benchmark a real folder")
	}
	fsys := os.DirFS(dir)

	for b.Loop() {
		if _, err := Tree(fsys); err != nil {
			b.Fatal(err)
		}
	}
}

// writeTree creates files as markdown pages under root, grouped like a real
// notes folder: sections containing topics, 20 pages per topic, each topic
// with an index page and an image. The files are empty because Tree only
// looks at names and never reads contents.
func writeTree(tb testing.TB, root string, files int) {
	tb.Helper()
	const perTopic = 20
	for i := range files {
		topic := filepath.Join(
			root,
			fmt.Sprintf("section-%02d", i/(perTopic*10)),
			fmt.Sprintf("topic-%03d", i/perTopic),
		)
		if i%perTopic == 0 {
			mustWrite(tb, filepath.Join(topic, "index.md"))
			mustWrite(tb, filepath.Join(topic, "diagram.png"))
		}
		mustWrite(tb, filepath.Join(topic, fmt.Sprintf("note-%05d.md", i)))
	}
}

// mustWrite creates an empty file at name, making its parent directories.
func mustWrite(tb testing.TB, name string) {
	tb.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(name, nil, 0o644); err != nil {
		tb.Fatal(err)
	}
}
