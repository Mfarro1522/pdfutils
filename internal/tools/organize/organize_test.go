package organize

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

func TestRunReordersAndDeletes(t *testing.T) {
	in := sample(t, 4)

	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "organizado",
		Options: map[string]any{"order": "3,1"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if n, err := pdf.PageCount(res.Outputs[0]); err != nil || n != 2 {
		t.Fatalf("pages = %d (%v), want 2", n, err)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestRunKeepsAllPages(t *testing.T) {
	in := sample(t, 3)
	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "organizado",
		Options: map[string]any{"order": "1-3"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if n, _ := pdf.PageCount(res.Outputs[0]); n != 3 {
		t.Fatalf("pages = %d, want 3", n)
	}
}

func TestRunValidation(t *testing.T) {
	in := sample(t, 3)
	for _, order := range []string{"", "abc", "0", "4", "5-9"} {
		if _, err := New().Run(context.Background(), tools.Request{
			Inputs:  []string{in},
			Suffix:  "x",
			Options: map[string]any{"order": order},
		}); err == nil {
			t.Fatalf("order %q must fail", order)
		}
	}
}
