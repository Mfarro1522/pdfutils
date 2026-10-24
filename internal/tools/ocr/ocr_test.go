package ocr

import (
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/ext"
	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

// fakeTesseract installs a tesseract stub that writes a fixture PDF
// to <arg2>.pdf, mirroring "tesseract in out -l lang pdf".
func fakeTesseract(t *testing.T, fixture string) {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "tesseract")
	body := `#!/bin/sh
cp "$FIXTURE" "$2.pdf"
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FIXTURE", fixture)
}

func imageFile(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte("fake image bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUnavailableWithoutTesseract(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tool := New()
	if tool.Available() {
		t.Fatal("must be unavailable without tesseract")
	}
	if tool.Dependency() != ext.Tesseract {
		t.Fatalf("dependency = %q", tool.Dependency())
	}
}

func TestRunSingleImage(t *testing.T) {
	fixture := filepath.Join(t.TempDir(), "fixture.pdf")
	if err := os.WriteFile(fixture, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeTesseract(t, fixture)

	res, err := New().Run(tools.Request{
		Inputs:  []string{imageFile(t, "scan.png")},
		Suffix:  "ocr",
		Options: map[string]any{"lang": "spa"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if base := filepath.Base(res.Outputs[0]); base != "scan_ocr.pdf" {
		t.Fatalf("got %s, want scan_ocr.pdf", base)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestRunMergesMultipleImages(t *testing.T) {
	fixture := filepath.Join(t.TempDir(), "fixture.pdf")
	if err := os.WriteFile(fixture, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeTesseract(t, fixture)

	res, err := New().Run(tools.Request{
		Inputs: []string{imageFile(t, "a.png"), imageFile(t, "b.jpg")},
		Suffix: "ocr",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if n, err := pdf.PageCount(res.Outputs[0]); err != nil || n != 2 {
		t.Fatalf("pages = %d (%v), want 2", n, err)
	}
}

func TestRunRejectsNonImages(t *testing.T) {
	fakeTesseract(t, "unused")
	in := []string{imageFile(t, "doc.pdf")}
	if _, err := New().Run(tools.Request{Inputs: in, Suffix: "x"}); err == nil {
		t.Fatal("non-image input must fail")
	}
}
