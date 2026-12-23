package content

import (
	"context"
	"io/fs"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// Site holds the content tree, shared by every request.
type Site struct {
	fsys     fs.FS
	tree     atomic.Pointer[Node]
	modTimes map[string]time.Time // guarded by mu
	mu       sync.RWMutex
}

// NewSite returns a Site for fsys with its tree already built.
func NewSite(fsys fs.FS) (*Site, error) {
	s := &Site{fsys: fsys}
	if _, err := s.RefreshTree(); err != nil {
		return nil, err
	}
	return s, nil
}

// Tree returns the latest tree, or nil if none has been built. It is shared
// between requests, so callers must not modify it.
func (s *Site) Tree() *Node {
	return s.tree.Load()
}

// RefreshTree rebuilds the tree if a directory has changed, and reports true if it has.
// On error the last good tree stays.
func (s *Site) RefreshTree() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.Tree() != nil && !changed(s.fsys, s.modTimes) {
		return false, nil
	}

	tree, modTimes, err := buildTree(s.fsys)
	if err != nil {
		return false, err
	}

	s.tree.Store(tree)
	s.modTimes = modTimes

	return true, nil
}

// WatchTree calls RefreshTree every interval until ctx is done.
func (s *Site) WatchTree(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	lastErr := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, err := s.RefreshTree()
			if err == nil {
				lastErr = ""
				continue
			}
			// Log a lasting problem once, not on every tick.
			if err.Error() != lastErr {
				slog.Error("refresh content tree", "error", err)
				lastErr = err.Error()
			}
		}
	}
}

// changed reports whether any of the directories in modTimes have been modified.
func changed(fsys fs.FS, modTimes map[string]time.Time) bool {
	for dir, recorded := range modTimes {
		info, err := fs.Stat(fsys, dir)
		if err != nil || !info.ModTime().Equal(recorded) {
			return true
		}
	}
	return false
}
