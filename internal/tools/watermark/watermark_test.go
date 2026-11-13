package watermark

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

func sample(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(p, testpdf.Build(2), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunDiagonal(t *testing.T) {
	in := sample(t)
	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "marcado",
		Options: map[string]any{"text": "CONFIDENCIAL", "opacity": 0.2},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if n, _ := pdf.PageCount(res.Outputs[0]); n != 2 {
		t.Fatalf("pages = %d, want 2", n)
	}
}

func TestRunCentered(t *testing.T) {
	in := sample(t)
	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "marcado",
		Options: map[string]any{"text": "BORRADOR", "diagonal": false},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestRunValidation(t *testing.T) {
	in := sample(t)
	if _, err := New().Run(context.Background(), tools.Request{
		Inputs: []string{in}, Suffix: "x", Options: map[string]any{"text": "  "},
	}); err == nil {
		t.Fatal("empty text must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "x",
		Options: map[string]any{"text": "h", "opacity": 5.0},
	}); err == nil {
		t.Fatal("opacity out of range must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: []string{in}, Suffix: "x"}); err == nil {
		t.Fatal("missing text must fail")
	}
}
