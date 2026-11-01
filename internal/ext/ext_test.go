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

func TestTesseractLangsSkipsHeaderAndHelperModels(t *testing.T) {
	dir := fakePath(t, "")
	script := "#!/bin/sh\necho 'List of available languages in \"/usr/share/tessdata/\" (4):'\n" +
		"printf 'eng\\nosd\\nspa\\nequ\\n'\n"
	if err := os.WriteFile(filepath.Join(dir, Tesseract), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := TesseractLangs()
	if err != nil {
		t.Fatalf("TesseractLangs: %v", err)
	}
	if len(got) != 2 || got[0] != "eng" || got[1] != "spa" {
		t.Fatalf("got %v, want [eng spa]", got)
	}
}

func TestTesseractLangsWithoutBinaryIsEmpty(t *testing.T) {
	fakePath(t, "")
	got, err := TesseractLangs()
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v (%v), want an empty list", got, err)
	}
}

func TestTesseractLangsReportsFailure(t *testing.T) {
	dir := fakePath(t, "")
	script := "#!/bin/sh\nexit 3\n"
	if err := os.WriteFile(filepath.Join(dir, Tesseract), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := TesseractLangs(); err == nil {
		t.Fatal("a failing tesseract must report the error")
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
