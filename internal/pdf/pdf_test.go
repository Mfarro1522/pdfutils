package pdf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var samplePDF = filepath.Join("..", "..", "testdata", "sample.pdf")

func TestPageCount(t *testing.T) {
	got, err := PageCount(samplePDF)
	if err != nil {
		t.Fatalf("PageCount: %v", err)
	}
	if got != 3 {
		t.Fatalf("got %d pages, want 3", got)
	}
}

func TestPageCountMissingFile(t *testing.T) {
	_, err := PageCount(filepath.Join(t.TempDir(), "nope.pdf"))
	if err == nil || !strings.HasPrefix(err.Error(), "pdf: open") {
		t.Fatalf("want open error, got %v", err)
	}
}

// PageCount must work with an unusable global config dir: it passes an
// explicit configuration instead of letting pdfcpu load its own.
func TestPageCountWithBrokenConfigHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "missing-dir"))
	n, err := PageCount(samplePDF)
	if err != nil || n != 3 {
		t.Fatalf("PageCount = %d (%v), want 3", n, err)
	}
}

func TestPageCountInvalidFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.pdf")
	if err := os.WriteFile(p, []byte("this is not a pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := PageCount(p); err == nil {
		t.Fatal("invalid file must fail")
	}
}

func TestValidate(t *testing.T) {
	if err := Validate(samplePDF); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestValidateInvalidFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.pdf")
	if err := os.WriteFile(p, []byte("still not a pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Validate(p)
	if err == nil || !strings.HasPrefix(err.Error(), "pdf: validate") {
		t.Fatalf("want validate error, got %v", err)
	}
}

// The engine must never touch the user's pdfcpu config: it writes there
// and panics when it cannot (read-only or corrupt config dir).
func TestEngineConfigIsIsolated(t *testing.T) {
	conf := newConfig()
	if !conf.Offline {
		t.Fatal("engine configuration must set Offline")
	}
	if conf.Path != "" {
		t.Fatalf("engine configuration must be stateless, got path %q", conf.Path)
	}
}

func TestRecoverPanicConvertsToError(t *testing.T) {
	var err error
	func() {
		defer recoverPanic("test", &err)
		panic("boom")
	}()
	if err == nil || !strings.Contains(err.Error(), "engine panic: boom") {
		t.Fatalf("want panic converted to error, got %v", err)
	}
}

func TestRecoverPanicKeepsNormalError(t *testing.T) {
	var err error
	func() {
		defer recoverPanic("test", &err)
		err = os.ErrInvalid
	}()
	if err != os.ErrInvalid {
		t.Fatalf("non-panic error must pass through, got %v", err)
	}
}
