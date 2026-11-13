package extract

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
	if err := os.WriteFile(p, testpdf.Build(5), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunExtractsSelection(t *testing.T) {
	in := sample(t)

	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "extraido",
		Options: map[string]any{"pages": "1,3-4"},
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

func TestRunValidation(t *testing.T) {
	in := sample(t)
	for _, pages := range []string{"", "abc", "0", "6", "2-9"} {
		if _, err := New().Run(context.Background(), tools.Request{
			Inputs:  []string{in},
			Suffix:  "x",
			Options: map[string]any{"pages": pages},
		}); err == nil {
			t.Fatalf("pages %q must fail", pages)
		}
	}
}
