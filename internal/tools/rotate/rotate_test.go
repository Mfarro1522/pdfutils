package rotate

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

func sample(t *testing.T, pages int) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(p, testpdf.Build(pages), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunRotatesWholeDocument(t *testing.T) {
	in := sample(t, 3)

	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "rotado",
		Options: map[string]any{"angle": float64(90)},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if n, err := pdf.PageCount(res.Outputs[0]); err != nil || n != 3 {
		t.Fatalf("pages = %d (%v), want 3", n, err)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestRunSelectedPages(t *testing.T) {
	in := sample(t, 3)
	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "rotado",
		Options: map[string]any{"angle": float64(180), "pages": "2"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestRunValidation(t *testing.T) {
	in := sample(t, 2)
	for _, opts := range []map[string]any{
		{"angle": float64(45)},
		{"angle": float64(90), "pages": "9"},
		{"angle": float64(90), "pages": "abc"},
	} {
		if _, err := New().Run(context.Background(), tools.Request{Inputs: []string{in}, Suffix: "x", Options: opts}); err == nil {
			t.Fatalf("options %v must fail", opts)
		}
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil, Suffix: "x"}); err == nil {
		t.Fatal("no inputs must fail")
	}
}
