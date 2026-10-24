package tools

import (
	"errors"
	"testing"
)

type fakeTool struct {
	id        string
	available bool
	result    Result
	err       error
}

func (f fakeTool) ID() string                  { return f.id }
func (f fakeTool) Available() bool             { return f.available }
func (f fakeTool) Run(Request) (Result, error) { return f.result, f.err }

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
	got, err := f.Run(Request{})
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
