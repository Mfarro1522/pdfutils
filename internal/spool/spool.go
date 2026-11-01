// Package spool holds the temporary folder of a page-by-page job: the
// frontend renders each PDF page with pdf.js and hands it over one call
// at a time, so its memory stays flat. The UI's central busy lock allows
// a single job at a time, which is all this store tracks.
package spool

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Store tracks the job in flight.
type Store struct {
	mu  sync.Mutex
	dir string
}

// NewStore returns a store with no job in flight.
func NewStore() *Store {
	return &Store{}
}

// Begin starts a job and returns its ID. A job left behind by an
// interrupted run (e.g. a webview reload) is discarded. The folder is
// private to the user because it holds pages of their documents.
func (s *Store) Begin() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeLocked()
	dir, err := os.MkdirTemp("", "pdfutils-job-")
	if err != nil {
		return "", fmt.Errorf("spool: %w", err)
	}
	s.dir = dir
	return filepath.Base(dir), nil
}

// Dir returns the folder of the job in flight. IDs are only ever
// compared, never joined into a path, so they cannot reach other files.
func (s *Store) Dir(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dir == "" || id == "" || filepath.Base(s.dir) != id {
		return "", fmt.Errorf("spool: unknown job %q", id)
	}
	return s.dir, nil
}

// End removes the job's folder; ending an unknown job is a no-op, so
// callers can end a job from every exit path.
func (s *Store) End(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dir != "" && filepath.Base(s.dir) == id {
		s.removeLocked()
	}
}

// Close removes whatever job is still in flight (app shutdown).
func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeLocked()
}

func (s *Store) removeLocked() {
	if s.dir != "" {
		_ = os.RemoveAll(s.dir)
		s.dir = ""
	}
}
