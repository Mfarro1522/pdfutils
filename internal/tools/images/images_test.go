package images

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

func imageFile(t *testing.T, name string) string {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewGray(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.Gray{Y: 200})
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunBuildsPDFFromImages(t *testing.T) {
	in := []string{imageFile(t, "a.png"), imageFile(t, "b.png")}

	res, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "imagenes"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if base := filepath.Base(res.Outputs[0]); base != "a_imagenes.pdf" {
		t.Fatalf("got %s, want a_imagenes.pdf", base)
	}
	if n, err := pdf.PageCount(res.Outputs[0]); err != nil || n != 2 {
		t.Fatalf("pages = %d (%v), want 2", n, err)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func jpegFile(t *testing.T, name string) string {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewGray(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.Gray{Y: 128})
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunAcceptsJpgExtension(t *testing.T) {
	in := []string{jpegFile(t, "photo.jpg")}
	res, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "imagenes"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if base := filepath.Base(res.Outputs[0]); base != "photo_imagenes.pdf" {
		t.Fatalf("got %s, want photo_imagenes.pdf", base)
	}
}

func TestRunRejectsOtherTypes(t *testing.T) {
	in := []string{imageFile(t, "notes.txt")}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "x"}); err == nil {
		t.Fatal("non-image input must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil, Suffix: "x"}); err == nil {
		t.Fatal("no inputs must fail")
	}
}
