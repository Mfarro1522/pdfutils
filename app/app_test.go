package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pdfutils/internal/ext"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
	"pdfutils/internal/tools/pdfoffice"
)

func TestToolsRegistryComplete(t *testing.T) {
	a := New()
	got := a.Tools()

	wantIDs := []string{
		"merge", "split", "compress", "rotate", "organize", "images",
		"watermark", "pagenumbers", "protect", "unlock", "extract",
		"metadata", "office", "pdfoffice", "ocr",
	}
	if len(got) != len(wantIDs) {
		t.Fatalf("Tools() returned %d entries, want %d", len(got), len(wantIDs))
	}
	for i, id := range wantIDs {
		if got[i].ID != id {
			t.Fatalf("Tools()[%d] = %q, want %q", i, got[i].ID, id)
		}
	}
	for _, info := range got {
		if info.ID == "office" {
			if info.Available != ext.Detect(ext.LibreOffice) {
				t.Fatal("office availability must follow soffice detection")
			}
		}
		if info.ID == "ocr" {
			if info.Available != ext.Detect(ext.Tesseract) {
				t.Fatal("ocr availability must follow tesseract detection")
			}
		}
	}
}

func TestRunValidation(t *testing.T) {
	a := New()

	if _, err := a.Run("", tools.Request{Inputs: []string{"a.pdf"}, Suffix: "x"}); err == nil {
		t.Error("empty tool ID must fail")
	}
	if _, err := a.Run("merge", tools.Request{}); err == nil {
		t.Error("empty inputs must fail")
	}
	if _, err := a.Run("merge", tools.Request{Inputs: []string{"a.pdf"}}); err == nil {
		t.Error("missing suffix must fail")
	}
	if _, err := a.Run("nope", tools.Request{Inputs: []string{"a.pdf"}, Suffix: "x"}); err == nil {
		t.Error("unknown tool must fail")
	}
}

func TestSaveImage(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "doc.pdf")
	if err := os.WriteFile(in, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}

	a := New()
	first, err := a.SaveImage(in, "imagenes", "png", 1, []byte("png-bytes-1"))
	if err != nil {
		t.Fatalf("SaveImage: %v", err)
	}
	second, err := a.SaveImage(in, "imagenes", "png", 2, []byte("png-bytes-2"))
	if err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	if base := filepath.Base(first.Outputs[0]); base != "doc_imagenes_1.png" {
		t.Fatalf("got %s, want doc_imagenes_1.png", base)
	}
	data, err := os.ReadFile(second.Outputs[0])
	if err != nil || string(data) != "png-bytes-2" {
		t.Fatalf("image content = %q (%v)", data, err)
	}

	if _, err := a.SaveImage(in, "imagenes", "jpg", 3, []byte("j")); err != nil {
		t.Fatalf("jpg: %v", err)
	} else if base := filepath.Base(first.Outputs[0]); filepath.Ext(base) != ".png" {
		t.Fatal("png extension expected for the first call")
	}
}

func TestSaveImageValidation(t *testing.T) {
	a := New()
	if _, err := a.SaveImage("", "x", "png", 1, []byte("a")); err == nil {
		t.Error("missing input must fail")
	}
	if _, err := a.SaveImage("a.pdf", "x", "png", 1, nil); err == nil {
		t.Error("missing data must fail")
	}
	if _, err := a.SaveImage("a.pdf", "x", "png", 0, []byte("a")); err == nil {
		t.Error("zero index must fail")
	}
}

func TestExternals(t *testing.T) {
	got := New().Externals()
	if got.Ghostscript != ext.Detect(ext.Ghostscript) {
		t.Fatal("ghostscript detection mismatch")
	}
	if got.Tesseract != ext.Detect(ext.Tesseract) {
		t.Fatal("tesseract detection mismatch")
	}
}

func TestReadFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "small.pdf")
	if err := os.WriteFile(p, []byte("content"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := New()
	data, err := a.ReadFile(p)
	if err != nil || string(data) != "content" {
		t.Fatalf("ReadFile = %q (%v)", data, err)
	}
	if _, err := a.ReadFile(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("missing file must fail")
	}
}

func TestOpenFileErrorsOnMissingHandler(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := New().OpenFile("/tmp/whatever"); err == nil || !strings.Contains(err.Error(), "xdg-open") {
		t.Fatalf("want xdg-open error, got %v", err)
	}
}

func TestPageJobBindings(t *testing.T) {
	a := New()
	t.Cleanup(func() { a.Shutdown(context.Background()) })

	input := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(input, testpdf.Build(1), 0o600); err != nil {
		t.Fatal(err)
	}
	job, err := a.BeginJob()
	if err != nil {
		t.Fatal(err)
	}
	page := pdfoffice.Page{Width: 612, Height: 792, Runs: []pdfoffice.Run{{Text: "hola", X: 72, Y: 100, Width: 20, Size: 12}}}
	if err := a.ConvertPage(job, 1, page); err != nil {
		t.Fatal(err)
	}
	res, err := a.Run("pdfoffice", tools.Request{
		Inputs:  []string{input},
		Suffix:  "convertido",
		Options: map[string]any{"job": job, "format": "docx"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Outputs) != 1 || filepath.Ext(res.Outputs[0]) != ".docx" {
		t.Errorf("outputs = %v", res.Outputs)
	}

	other, err := a.BeginJob()
	if err != nil {
		t.Fatal(err)
	}
	a.AbortJob(other)
	if err := a.ConvertPage(other, 1, page); err == nil {
		t.Error("an aborted job took a page")
	}
	if err := a.OCRPage("nope", 1, 150, "spa", []byte("x")); err == nil {
		t.Error("OCR on an unknown job")
	}
}

func TestOCRLanguagesBinding(t *testing.T) {
	if _, err := New().OCRLanguages(); err != nil {
		t.Errorf("OCRLanguages: %v", err)
	}
}
