package content

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"
)

func TestBuildTreeRecordsDirectories(t *testing.T) {
	when := time.Unix(100, 0)
	_, got, err := buildTree(fstest.MapFS{
		".":         folder(when),
		"docs":      folder(when),
		"empty":     folder(when), // pruned from the tree, but still recorded
		".git":      folder(when),
		"_mdash":    folder(when),
		"docs/a.md": file(""),
	})
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]time.Time{".": when, "docs": when, "empty": when}
	if !maps.EqualFunc(got, want, time.Time.Equal) {
		t.Errorf("buildTree recorded %v, want %v", got, want)
	}
}

func TestRefreshTree(t *testing.T) {
	before, after := time.Unix(100, 0), time.Unix(200, 0)

	tests := []struct {
		name    string
		change  func(files fstest.MapFS)
		changed bool
		want    *Node
	}{
		{
			name:    "nothing changed",
			change:  func(fstest.MapFS) {},
			changed: false,
			want:    root(page("a", "/a")),
		},
		{
			name: "page added",
			change: func(files fstest.MapFS) {
				files["b.md"] = file("")
				files["."] = folder(after)
			},
			changed: true,
			want:    root(page("a", "/a"), page("b", "/b")),
		},
		{
			name: "page removed",
			change: func(files fstest.MapFS) {
				delete(files, "a.md")
				files["."] = folder(after)
			},
			changed: true,
			want:    root(),
		},
		{
			name: "page added to a folder that was empty",
			change: func(files fstest.MapFS) {
				files["empty/b.md"] = file("")
				files["empty"] = folder(after)
			},
			changed: true,
			want:    root(dir("empty", "/empty/", page("b", "/empty/b")), page("a", "/a")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := fstest.MapFS{
				".":     folder(before),
				"empty": folder(before),
				"a.md":  file(""),
			}
			site, err := NewSite(files)
			if err != nil {
				t.Fatal(err)
			}
			old := site.Tree()

			tt.change(files)
			changed, err := site.RefreshTree()
			if err != nil {
				t.Fatal(err)
			}

			if changed != tt.changed {
				t.Errorf("RefreshTree() = %v, want %v", changed, tt.changed)
			}
			if rebuilt := site.Tree() != old; rebuilt != tt.changed {
				t.Errorf("tree rebuilt = %v, want %v", rebuilt, tt.changed)
			}
			if got, want := dumpTree(site.Tree()), dumpTree(tt.want); got != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// A failed refresh keeps the last good tree, and a later one can recover.
func TestRefreshTreeError(t *testing.T) {
	parent := t.TempDir()
	notes, moved := filepath.Join(parent, "notes"), filepath.Join(parent, "moved")
	if err := os.Mkdir(notes, 0o755); err != nil {
		t.Fatal(err)
	}
	writePage(t, notes, "a.md")

	site, err := NewSite(os.DirFS(notes))
	if err != nil {
		t.Fatal(err)
	}
	old := site.Tree()

	if err := os.Rename(notes, moved); err != nil {
		t.Fatal(err)
	}
	if _, err := site.RefreshTree(); err == nil {
		t.Fatal("RefreshTree() succeeded with the folder missing")
	}
	if site.Tree() != old {
		t.Error("the last good tree was replaced after an error")
	}

	writePage(t, moved, "b.md")
	setModTime(t, moved)
	if err := os.Rename(moved, notes); err != nil {
		t.Fatal(err)
	}
	if _, err := site.RefreshTree(); err != nil {
		t.Fatal(err)
	}
	if got := len(site.Tree().Children); got != 2 {
		t.Errorf("got %d pages after recovering, want 2", got)
	}
}

// It uses real files because the race detector would report sharing a MapFS
// between the test and the watcher.
func TestWatchTree(t *testing.T) {
	dir := t.TempDir()
	writePage(t, dir, "a.md")

	synctest.Test(t, func(t *testing.T) {
		site, err := NewSite(os.DirFS(dir))
		if err != nil {
			t.Fatal(err)
		}
		go site.WatchTree(t.Context(), time.Second)

		// The first tick finds nothing new, and must not stop the watcher.
		time.Sleep(time.Second)
		synctest.Wait()

		writePage(t, dir, "b.md")
		setModTime(t, dir)
		if got := len(site.Tree().Children); got != 1 {
			t.Errorf("got %d pages before the next tick, want 1", got)
		}

		time.Sleep(time.Second)
		synctest.Wait()
		if got := len(site.Tree().Children); got != 2 {
			t.Errorf("got %d pages after the next tick, want 2", got)
		}
	})
}

func folder(modTime time.Time) *fstest.MapFile {
	return &fstest.MapFile{Mode: fs.ModeDir, ModTime: modTime}
}

func writePage(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

// setModTime gives dir a fixed modification time, so that a test doesn't
// depend on two real changes having different times.
func setModTime(t *testing.T, dir string) {
	t.Helper()
	if err := os.Chtimes(dir, time.Time{}, time.Unix(1, 0)); err != nil {
		t.Fatal(err)
	}
}
