package spool

import (
	"os"
	"runtime"
	"testing"
)

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestBeginCreatesPrivateFolder(t *testing.T) {
	s := NewStore()
	defer s.Close()

	id, err := s.Begin()
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	dir, err := s.Dir(id)
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	fi, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	// Windows has no mode bits: there the folder inherits the ACL of the
	// user's own temp folder.
	if perm := fi.Mode().Perm(); perm != 0o700 && runtime.GOOS != "windows" {
		t.Fatalf("perm = %o, want 700", perm)
	}
}

func TestDirRejectsUnknownIDs(t *testing.T) {
	s := NewStore()
	defer s.Close()

	if _, err := s.Dir("nope"); err == nil {
		t.Fatal("no job in flight must fail")
	}
	if _, err := s.Begin(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "..", "../..", "/etc", "nope"} {
		if _, err := s.Dir(id); err == nil {
			t.Fatalf("Dir(%q) must fail", id)
		}
	}
}

func TestBeginDiscardsPreviousJob(t *testing.T) {
	s := NewStore()
	defer s.Close()

	first, err := s.Begin()
	if err != nil {
		t.Fatal(err)
	}
	firstDir, _ := s.Dir(first)

	second, err := s.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if exists(firstDir) {
		t.Fatal("the interrupted job's folder must be removed")
	}
	if _, err := s.Dir(first); err == nil {
		t.Fatal("the interrupted job must be gone")
	}
	if _, err := s.Dir(second); err != nil {
		t.Fatalf("Dir(second): %v", err)
	}
}

func TestEndRemovesOnlyTheNamedJob(t *testing.T) {
	s := NewStore()
	defer s.Close()

	id, err := s.Begin()
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := s.Dir(id)

	s.End("nope")
	if !exists(dir) {
		t.Fatal("ending another ID must not touch the job")
	}
	s.End(id)
	if exists(dir) {
		t.Fatal("End must remove the folder")
	}
	s.End(id) // Idempotent: every exit path may call it.
}

func TestCloseRemovesJobInFlight(t *testing.T) {
	s := NewStore()
	id, err := s.Begin()
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := s.Dir(id)
	s.Close()
	if exists(dir) {
		t.Fatal("Close must remove the folder")
	}
}
