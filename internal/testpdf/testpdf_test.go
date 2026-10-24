package testpdf

import (
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/pdf"
)

func TestBuildProducesValidPDF(t *testing.T) {
	for _, pages := range []int{1, 3, 10} {
		p := filepath.Join(t.TempDir(), "sample.pdf")
		if err := os.WriteFile(p, Build(pages), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := pdf.Validate(p); err != nil {
			t.Fatalf("%d pages: %v", pages, err)
		}
		if got, err := pdf.PageCount(p); err != nil || got != pages {
			t.Fatalf("%d pages: got %d (%v)", pages, got, err)
		}
	}
}
