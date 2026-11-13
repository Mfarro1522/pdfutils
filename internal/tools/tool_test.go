package tools

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

type fakeTool struct {
	id        string
	available bool
	result    Result
	err       error
}

func (f fakeTool) ID() string                                   { return f.id }
func (f fakeTool) Available() bool                              { return f.available }
func (f fakeTool) Run(context.Context, Request) (Result, error) { return f.result, f.err }

func TestRegisterAndList(t *testing.T) {
	r := NewRegistry()
	a := fakeTool{id: "merge"}
	b := fakeTool{id: "split"}

	if err := r.Register(a); err != nil {
		t.Fatalf("register a: %v", err)
	}
	if err := r.Register(b); err != nil {
		t.Fatalf("register b: %v", err)
	}

	got := r.List()
	if len(got) != 2 || got[0].ID() != "merge" || got[1].ID() != "split" {
		t.Fatalf("List() = %v, want [merge split] in registration order", ids(got))
	}
}

func TestRegisterDuplicate(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(fakeTool{id: "merge"}); err != nil {
		t.Fatalf("register: %v", err)
	}
	err := r.Register(fakeTool{id: "merge"})
	if err == nil {
		t.Fatal("duplicate register must fail")
	}
	if r.List(); len(r.List()) != 1 {
		t.Fatal("duplicate register must not grow the registry")
	}
}

func TestRegisterEmptyID(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(fakeTool{id: ""}); err == nil {
		t.Fatal("empty ID must fail")
	}
}

func TestGet(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(fakeTool{id: "rotate"}); err != nil {
		t.Fatalf("register: %v", err)
	}

	if _, ok := r.Get("rotate"); !ok {
		t.Fatal("Get(rotate) not found")
	}
	if _, ok := r.Get("nope"); ok {
		t.Fatal("Get(nope) must not be found")
	}
}

func TestListIsACopy(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(fakeTool{id: "merge"}); err != nil {
		t.Fatalf("register: %v", err)
	}
	l := r.List()
	l[0] = fakeTool{id: "mutated"}
	if r.List()[0].ID() != "merge" {
		t.Fatal("List() must return a copy")
	}
}

func TestFakeToolContract(t *testing.T) {
	want := Result{Outputs: []string{"out.pdf"}}
	f := fakeTool{id: "t", available: true, result: want, err: errors.New("boom")}
	if f.ID() != "t" || !f.Available() {
		t.Fatal("unexpected fake state")
	}
	got, err := f.Run(context.Background(), Request{})
	if err == nil || errors.Is(err, errors.New("other")) {
		t.Fatal("Run must return the tool error")
	}
	if len(got.Outputs) != 1 || got.Outputs[0] != "out.pdf" {
		t.Fatalf("Run() = %v, want %v", got, want)
	}
}

func ids(ts []Tool) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.ID()
	}
	return out
}

func TestReviewMoveOverCopyFallback(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.bin")
	dst := filepath.Join(dir, "dst.bin")

	want := bytes.Repeat([]byte("pdfutils-stream-payload-"), 1024)
	if err := os.WriteFile(src, want, 0o600); err != nil {
		t.Fatal(err)
	}
	// Reserve an empty destination like fsout does.
	if err := os.WriteFile(dst, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	failRename := func(string, string) error { return errors.New("EXDEV") }
	if err := moveOver(src, dst, failRename); err != nil {
		t.Fatalf("moveOver fallback: %v", err)
	}

	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read dst: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("dst content mismatch: got %d bytes, want %d bytes", len(got), len(want))
	}
	if _, err := os.Stat(src); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("src must be removed after fallback copy, got stat err = %v", err)
	}
}
