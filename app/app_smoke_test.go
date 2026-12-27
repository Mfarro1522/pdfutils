package app

import (
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/fakebin"
	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

func mustNew(t *testing.T) *App {
	t.Helper()
	a, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a
}

// smoke runs a tool end to end through App.Run — the same path the UI
// takes — and checks that a valid PDF came out.
func smoke(t *testing.T, toolID string, inputs []string, opts map[string]any) tools.Result {
	t.Helper()
	a := mustNew(t)
	res, err := a.Run(toolID, tools.Request{Inputs: inputs, Suffix: "salida", Options: opts})
	if err != nil {
		t.Fatalf("%s: Run: %v", toolID, err)
	}
	if len(res.Outputs) == 0 {
		t.Fatalf("%s: no outputs", toolID)
	}
	for _, out := range res.Outputs {
		if err := pdf.Validate(out); err != nil {
			t.Errorf("%s: output %s not valid: %v", toolID, out, err)
		}
	}
	return res
}

func pdfIn(t *testing.T, dir, name string, pages int) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, testpdf.Build(pages), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestSmokeMVPTools exercises every no-dependency tool through the
// binding layer, like the UI does.
func TestSmokeMVPTools(t *testing.T) {
	dir := t.TempDir()
	two := []string{pdfIn(t, dir, "a.pdf", 2), pdfIn(t, dir, "b.pdf", 3)}
	one := []string{pdfIn(t, dir, "c.pdf", 4)}

	t.Run("merge", func(t *testing.T) { smoke(t, "merge", two, nil) })
	t.Run("split-ranges", func(t *testing.T) {
		smoke(t, "split", one, map[string]any{"mode": "ranges", "ranges": "1-2,3-4"})
	})
	t.Run("split-each", func(t *testing.T) {
		smoke(t, "split", one, map[string]any{"mode": "each"})
	})
	t.Run("compress", func(t *testing.T) { smoke(t, "compress", one, nil) })
	t.Run("rotate", func(t *testing.T) { smoke(t, "rotate", one, map[string]any{"angle": float64(90)}) })
	t.Run("organize", func(t *testing.T) { smoke(t, "organize", one, map[string]any{"order": "2,1"}) })
	t.Run("watermark", func(t *testing.T) {
		smoke(t, "watermark", one, map[string]any{"text": "DRAFT"})
	})
	t.Run("pagenumbers", func(t *testing.T) { smoke(t, "pagenumbers", one, nil) })
	t.Run("extract", func(t *testing.T) { smoke(t, "extract", one, map[string]any{"pages": "1,3"}) })
	t.Run("metadata-set", func(t *testing.T) {
		set := smoke(t, "metadata", one, map[string]any{"mode": "set", "title": "T"})
		smoke(t, "metadata", set.Outputs, map[string]any{"mode": "clear"})
	})
}

func TestSmokeProtectUnlock(t *testing.T) {
	dir := t.TempDir()
	in := pdfIn(t, dir, "secret.pdf", 2)

	// The protected file cannot be validated without the password,
	// which is the point; check it exists and is non-empty instead.
	protected := smokeNoValidate(t, "protect", []string{in}, map[string]any{"userPw": "pw"})
	smoke(t, "unlock", protected.Outputs, map[string]any{"password": "pw"})
}

// smokeNoValidate is smoke without the pdfcpu validation pass, for
// outputs that legitimately need a password to open.
func smokeNoValidate(t *testing.T, toolID string, inputs []string, opts map[string]any) tools.Result {
	t.Helper()
	a := mustNew(t)
	res, err := a.Run(toolID, tools.Request{Inputs: inputs, Suffix: "salida", Options: opts})
	if err != nil {
		t.Fatalf("%s: Run: %v", toolID, err)
	}
	for _, out := range res.Outputs {
		fi, err := os.Stat(out)
		if err != nil || fi.Size() == 0 {
			t.Errorf("%s: output %s missing or empty", toolID, out)
		}
	}
	return res
}

func TestSmokeMetadataGet(t *testing.T) {
	dir := t.TempDir()
	a := mustNew(t)
	res, err := a.Run("metadata", tools.Request{
		Inputs:  []string{pdfIn(t, dir, "d.pdf", 1)},
		Suffix:  "salida",
		Options: map[string]any{"mode": "get"},
	})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if res.Info == nil {
		t.Fatal("get must return properties in Info")
	}
}

// TestSmokeUnavailableTool proves the registry refuses to run a tool
// whose external dependency is missing.
func TestSmokeUnavailableTool(t *testing.T) {
	dir := t.TempDir()
	fakebin.Isolate(t)
	a := mustNew(t)

	in := pdfIn(t, dir, "img.png", 1)
	if _, err := a.Run("ocr", tools.Request{Inputs: []string{in}, Suffix: "x"}); err == nil {
		t.Fatal("ocr must be unavailable without tesseract")
	}
}
