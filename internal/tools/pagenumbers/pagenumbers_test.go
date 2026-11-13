package pagenumbers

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
	if err := os.WriteFile(p, testpdf.Build(3), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunAllPositionsAndFormats(t *testing.T) {
	in := sample(t)
	for _, opts := range []map[string]any{
		{},
		{"format": "n-of-total"},
		{"format": "n", "position": "bottom-right", "start": float64(1)},
		{"position": "top-center"},
		{"position": "top-left", "start": float64(4)},
	} {
		res, err := New().Run(context.Background(), tools.Request{Inputs: []string{in}, Suffix: "numerado", Options: opts})
		if err != nil {
			t.Fatalf("options %v: %v", opts, err)
		}
		if err := pdf.Validate(res.Outputs[0]); err != nil {
			t.Fatalf("options %v: validate: %v", opts, err)
		}
		if n, _ := pdf.PageCount(res.Outputs[0]); n != 3 {
			t.Fatalf("options %v: pages = %d, want 3", opts, n)
		}
	}
}

func TestRunValidation(t *testing.T) {
	in := sample(t)
	if _, err := New().Run(context.Background(), tools.Request{
		Inputs: []string{in}, Suffix: "x", Options: map[string]any{"format": "roman"},
	}); err == nil {
		t.Fatal("unknown format must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{
		Inputs: []string{in}, Suffix: "x", Options: map[string]any{"position": "middle"},
	}); err == nil {
		t.Fatal("unknown position must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil, Suffix: "x"}); err == nil {
		t.Fatal("no inputs must fail")
	}
}
