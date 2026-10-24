package app

import (
	"testing"

	"pdfutils/internal/tools"
)

type fakeTool struct {
	id        string
	available bool
	outputs   []string
}

func (f fakeTool) ID() string      { return f.id }
func (f fakeTool) Available() bool { return f.available }
func (f fakeTool) Run(tools.Request) (tools.Result, error) {
	return tools.Result{Outputs: f.outputs}, nil
}

func newTestApp(ts ...fakeTool) *App {
	a := New()
	for _, t := range ts {
		if err := a.registry.Register(t); err != nil {
			panic(err)
		}
	}
	return a
}

func TestToolsEmpty(t *testing.T) {
	a := newTestApp()
	if got := a.Tools(); len(got) != 0 {
		t.Fatalf("Tools() = %v, want empty", got)
	}
}

func TestTools(t *testing.T) {
	a := newTestApp(fakeTool{id: "merge", available: true}, fakeTool{id: "ocr", available: false})

	got := a.Tools()
	if len(got) != 2 {
		t.Fatalf("Tools() = %v, want 2 entries", got)
	}
	if got[0].ID != "merge" || !got[0].Available {
		t.Errorf("Tools()[0] = %+v, want merge/available", got[0])
	}
	if got[1].ID != "ocr" || got[1].Available {
		t.Errorf("Tools()[1] = %+v, want ocr/unavailable", got[1])
	}
}

func TestRunValidation(t *testing.T) {
	a := newTestApp(fakeTool{id: "merge", available: true})

	if _, err := a.Run("", tools.Request{Inputs: []string{"a.pdf"}}); err == nil {
		t.Error("empty tool ID must fail")
	}
	if _, err := a.Run("merge", tools.Request{}); err == nil {
		t.Error("empty inputs must fail")
	}
	if _, err := a.Run("nope", tools.Request{Inputs: []string{"a.pdf"}}); err == nil {
		t.Error("unknown tool must fail")
	}
}

func TestRunUnavailable(t *testing.T) {
	a := newTestApp(fakeTool{id: "ocr", available: false})
	if _, err := a.Run("ocr", tools.Request{Inputs: []string{"a.pdf"}}); err == nil {
		t.Fatal("unavailable tool must fail")
	}
}

func TestRunDispatch(t *testing.T) {
	a := newTestApp(fakeTool{id: "merge", available: true, outputs: []string{"out_unido.pdf"}})

	got, err := a.Run("merge", tools.Request{Inputs: []string{"a.pdf", "b.pdf"}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(got.Outputs) != 1 || got.Outputs[0] != "out_unido.pdf" {
		t.Fatalf("Run() = %+v, want out_unido.pdf", got)
	}
}
