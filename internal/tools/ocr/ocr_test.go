package ocr

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pdfutils/internal/ext"
	"pdfutils/internal/pdf"
	"pdfutils/internal/spool"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

// fakeTesseract installs a tesseract stub that writes a fixture PDF
// to <arg2>.pdf, mirroring "tesseract in out -l lang pdf", and logs its
// arguments to $TESS_LOG.
func fakeTesseract(t *testing.T, fixture string) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "tesseract")
	body := `#!/bin/sh
echo "$@" >> "$TESS_LOG"
cp "$FIXTURE" "$2.pdf"
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "calls.log")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FIXTURE", fixture)
	t.Setenv("TESS_LOG", log)
	return log
}

func imageFile(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte("fake image bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func onePageFixture(t *testing.T) string {
	t.Helper()
	fixture := filepath.Join(t.TempDir(), "fixture.pdf")
	if err := os.WriteFile(fixture, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func newTool(t *testing.T) *Tool {
	t.Helper()
	jobs := spool.NewStore()
	t.Cleanup(jobs.Close)
	return New(jobs)
}

func TestUnavailableWithoutTesseract(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tool := newTool(t)
	if tool.Available() {
		t.Fatal("must be unavailable without tesseract")
	}
	if tool.Dependency() != ext.Tesseract {
		t.Fatalf("dependency = %q", tool.Dependency())
	}
}

func TestRunSingleImage(t *testing.T) {
	fakeTesseract(t, onePageFixture(t))

	res, err := newTool(t).Run(context.Background(), tools.Request{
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
	fakeTesseract(t, onePageFixture(t))

	res, err := newTool(t).Run(context.Background(), tools.Request{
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

func TestRunRejectsPDFWithoutAJob(t *testing.T) {
	fakeTesseract(t, "unused")
	in := []string{imageFile(t, "doc.pdf")}
	if _, err := newTool(t).Run(context.Background(), tools.Request{Inputs: in, Suffix: "x"}); err == nil {
		t.Fatal("non-image input must fail")
	}
}

func TestRunPDFJobKeepsPagesThatAlreadyHadText(t *testing.T) {
	log := fakeTesseract(t, onePageFixture(t))
	jobs := spool.NewStore()
	defer jobs.Close()
	tool := New(jobs)

	in := filepath.Join(t.TempDir(), "scan.pdf")
	if err := os.WriteFile(in, testpdf.Build(3), 0o644); err != nil {
		t.Fatal(err)
	}
	job, err := jobs.Begin()
	if err != nil {
		t.Fatal(err)
	}
	dir, _ := jobs.Dir(job)

	// Only page 2 is a scan: pages 1 and 3 come from the original.
	if err := tool.AddPage(context.Background(), job, 2, 300, "eng", []byte("jpeg bytes")); err != nil {
		t.Fatalf("AddPage: %v", err)
	}
	calls, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	args := string(calls)
	for _, want := range []string{"--dpi 300", "-l eng", " pdf"} {
		if !strings.Contains(args, want) {
			t.Fatalf("tesseract args %q lack %q", args, want)
		}
	}

	res, err := tool.Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "ocr",
		Options: map[string]any{"job": job, "pages": float64(3)},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if base := filepath.Base(res.Outputs[0]); base != "scan_ocr.pdf" {
		t.Fatalf("got %s", base)
	}
	if n, err := pdf.PageCount(res.Outputs[0]); err != nil || n != 3 {
		t.Fatalf("pages = %d (%v), want 3", n, err)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("the job folder must be removed after the run")
	}
	if original, err := pdf.PageCount(in); err != nil || original != 3 {
		t.Fatalf("original changed: %d (%v)", original, err)
	}
}

func TestRunPDFJobWithNothingToRecognizeFails(t *testing.T) {
	jobs := spool.NewStore()
	defer jobs.Close()
	in := filepath.Join(t.TempDir(), "text.pdf")
	if err := os.WriteFile(in, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}
	job, err := jobs.Begin()
	if err != nil {
		t.Fatal(err)
	}
	_, err = New(jobs).Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "ocr",
		Options: map[string]any{"job": job, "pages": float64(1)},
	})
	if err == nil {
		t.Fatal("a job without recognized pages must fail")
	}
	entries, _ := os.ReadDir(filepath.Dir(in))
	if len(entries) != 1 {
		t.Fatalf("no output may be left behind, got %d files", len(entries))
	}
}

func TestAddPageValidation(t *testing.T) {
	fakeTesseract(t, onePageFixture(t))
	jobs := spool.NewStore()
	defer jobs.Close()
	tool := New(jobs)

	if err := tool.AddPage(context.Background(), "nope", 1, 300, "spa", []byte("x")); err == nil {
		t.Fatal("unknown job must fail")
	}
	job, err := jobs.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if err := tool.AddPage(context.Background(), job, 0, 300, "spa", []byte("x")); err == nil {
		t.Fatal("page index must be 1-based")
	}
	if err := tool.AddPage(context.Background(), job, 1, 0, "spa", []byte("x")); err == nil {
		t.Fatal("dpi must be positive")
	}
	if err := tool.AddPage(context.Background(), job, 1, 300, "spa", nil); err == nil {
		t.Fatal("empty image must fail")
	}
}

func TestAddPageReportsTesseractFailure(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "tesseract")
	body := "#!/bin/sh\necho \"Failed loading language 'spa'\" >&2\nexit 1\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	jobs := spool.NewStore()
	defer jobs.Close()
	job, err := jobs.Begin()
	if err != nil {
		t.Fatal(err)
	}
	err = New(jobs).AddPage(context.Background(), job, 1, 300, "spa", []byte("x"))
	if err == nil || !strings.Contains(err.Error(), "spa") {
		t.Fatalf("want the tesseract message, got %v", err)
	}
}

func TestRunWithoutInputsFails(t *testing.T) {
	if _, err := newTool(t).Run(context.Background(), tools.Request{Suffix: "x"}); err == nil {
		t.Fatal("no inputs must fail")
	}
}

func TestRunPDFJobUnknownJobFails(t *testing.T) {
	in := filepath.Join(t.TempDir(), "a.pdf")
	_, err := newTool(t).Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "x",
		Options: map[string]any{"job": "nope", "pages": float64(1)},
	})
	if err == nil {
		t.Fatal("unknown job must fail")
	}
}

// Tesseract exits with 0 without a PDF when its configs are missing, and
// what it printed is the only clue for whoever reads the error.
func TestNoPDFErrorCarriesTesseractOutput(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "tesseract")
	body := "#!/bin/sh\necho \"read_params_file: Can't open pdf\"\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	tool := newTool(t)
	_, err := tool.Run(context.Background(), tools.Request{Inputs: []string{imageFile(t, "a.png")}, Suffix: "ocr"})
	if err == nil || !strings.Contains(err.Error(), "Can't open pdf") {
		t.Errorf("err = %v", err)
	}
}
