package ext

import (
	"os"
	"path/filepath"
	"testing"
)

// fakePath returns a temp dir set as PATH, optionally containing an
// executable file named bin.
func fakePath(t *testing.T, bin string) string {
	t.Helper()
	dir := t.TempDir()
	if bin != "" {
		p := filepath.Join(dir, bin)
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	return dir
}

func TestDetectFound(t *testing.T) {
	fakePath(t, Ghostscript)
	if !Detect(Ghostscript) {
		t.Fatal("gs should be detected when present on PATH")
	}
}

func TestDetectMissing(t *testing.T) {
	fakePath(t, "")
	if Detect(Ghostscript) {
		t.Fatal("gs should not be detected on an empty PATH")
	}
}

func TestDetectAll(t *testing.T) {
	fakePath(t, Tesseract)
	got := DetectAll()
	if got.Tesseract != true {
		t.Error("tesseract should be true")
	}
	if got.Ghostscript || got.LibreOffice {
		t.Errorf("ghostscript/libreoffice should be false, got %+v", got)
	}
}
