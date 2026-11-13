package ext

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pdfutils/internal/apperr"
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

func TestReviewInvokeCancel(t *testing.T) {
	if !Detect("sleep") {
		t.Skip("sleep not installed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(80*time.Millisecond, cancel)

	start := time.Now()
	_, err := Invoke(ctx, "sleep", "30")
	elapsed := time.Since(start)

	if elapsed >= 2*time.Second {
		t.Fatalf("Invoke took %v after cancel, want < 2s", elapsed)
	}
	if err == nil {
		t.Fatal("cancelled Invoke must fail")
	}
	if got := apperr.CodeOf(err); got != apperr.Cancelled {
		t.Fatalf("CodeOf(err) = %q, want %q (%v)", got, apperr.Cancelled, err)
	}
}

func TestReviewInvokeTimeout(t *testing.T) {
	if !Detect("sleep") {
		t.Skip("sleep not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := Invoke(ctx, "sleep", "30")
	elapsed := time.Since(start)

	if elapsed >= 2*time.Second {
		t.Fatalf("Invoke took %v after timeout, want < 2s", elapsed)
	}
	if err == nil {
		t.Fatal("timed-out Invoke must fail")
	}
	if got := apperr.CodeOf(err); got != apperr.Timeout {
		t.Fatalf("CodeOf(err) = %q, want %q (%v)", got, apperr.Timeout, err)
	}
}
