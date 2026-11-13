package compress

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"pdfutils/internal/ext"
	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

func sample(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(p, testpdf.Build(5), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRunWithPdfcpu(t *testing.T) {
	in := sample(t)

	res, err := New().Run(context.Background(), tools.Request{Inputs: []string{in}, Suffix: "comprimido"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if n, _ := pdf.PageCount(res.Outputs[0]); n != 5 {
		t.Fatalf("pages = %d, want 5", n)
	}
	if res.Info["engine"] != "pdfcpu" {
		t.Fatalf("engine = %v, want pdfcpu", res.Info["engine"])
	}
	if res.Info["beforeBytes"].(int64) == 0 || res.Info["afterBytes"].(int64) == 0 {
		t.Fatal("sizes must be reported")
	}
}

// fakeGhostscript installs a gs stub that copies the input PDF onto
// the requested output, enough to exercise the ext path.
func fakeGhostscript(t *testing.T, fixture string) {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "gs")
	body := `#!/bin/sh
out=""
in=""
for a in "$@"; do
  case "$a" in
    -sOutputFile=*) out="${a#-sOutputFile=}" ;;
    -*) ;;
    *) in="$a" ;;
  esac
done
cp "$in" "$out"
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestRunWithGhostscript(t *testing.T) {
	in := sample(t)
	fakeGhostscript(t, in)

	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "comprimido",
		Options: map[string]any{"engine": "gs", "level": "ebook"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if res.Info["engine"] != "gs" {
		t.Fatalf("engine = %v, want gs", res.Info["engine"])
	}
}

func TestRunValidation(t *testing.T) {
	in := sample(t)
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil, Suffix: "x"}); err == nil {
		t.Fatal("no inputs must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: []string{in, in}, Suffix: "x"}); err == nil {
		t.Fatal("two inputs must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "x",
		Options: map[string]any{"engine": "nope"},
	}); err == nil {
		t.Fatal("unknown engine must fail")
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "x",
		Options: map[string]any{"engine": "gs"},
	}); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Fatalf("missing gs must fail with install hint, got %v", err)
	}
}

func TestReviewGhostscriptPercent(t *testing.T) {
	if !ext.Detect(ext.Ghostscript) {
		t.Skip("ghostscript not installed")
	}
	dir := t.TempDir()
	in1 := filepath.Join(dir, "100%d report.pdf")
	in2 := filepath.Join(dir, "50% off.pdf")
	sentinel := filepath.Join(dir, "1001 report_c.pdf")
	sentinelBody := []byte("keep-me-intact")

	for _, p := range []string{in1, in2} {
		if err := os.WriteFile(p, testpdf.Build(1), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(sentinel, sentinelBody, 0o644); err != nil {
		t.Fatal(err)
	}

	tool := New()
	for _, in := range []string{in1, in2} {
		res, err := tool.Run(context.Background(), tools.Request{
			Inputs:  []string{in},
			Suffix:  "c",
			Options: map[string]any{"engine": "gs", "level": "ebook"},
		})
		if err != nil {
			t.Fatalf("compress %q: %v", in, err)
		}
		if err := pdf.Validate(res.Outputs[0]); err != nil {
			t.Fatalf("validate %q: %v", res.Outputs[0], err)
		}
	}

	gotSentinel, err := os.ReadFile(sentinel)
	if err != nil {
		t.Fatalf("read sentinel: %v", err)
	}
	if !bytes.Equal(gotSentinel, sentinelBody) {
		t.Fatalf("sentinel modified: got %q, want %q", gotSentinel, sentinelBody)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	want := []string{
		"100%d report.pdf",
		"100%d report_c.pdf",
		"1001 report_c.pdf",
		"50% off.pdf",
		"50% off_c.pdf",
	}
	if len(names) != len(want) {
		t.Fatalf("entries = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("entries = %v, want %v", names, want)
		}
	}
}
