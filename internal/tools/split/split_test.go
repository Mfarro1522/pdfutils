package split

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

func sample(t *testing.T, pages int) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(p, testpdf.Build(pages), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestParseRanges(t *testing.T) {
	got, err := ParseRanges("1-3,5,7-", 10)
	if err != nil {
		t.Fatalf("ParseRanges: %v", err)
	}
	want := []string{"1-3", "5-5", "7-10"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestParseRangesErrors(t *testing.T) {
	for _, bad := range []string{"", "0", "11", "3-1", "2-11", "-3", "a", "1,,2"} {
		if _, err := ParseRanges(bad, 10); err == nil {
			t.Fatalf("ranges %q must fail", bad)
		}
	}
}

func TestRunByRanges(t *testing.T) {
	in := sample(t, 5)

	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "dividido",
		Options: map[string]any{"mode": "ranges", "ranges": "1-2,3-5"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Outputs) != 2 {
		t.Fatalf("outputs = %v, want 2 files", res.Outputs)
	}
	wantPages := []int{2, 3}
	for i, out := range res.Outputs {
		n, err := pdf.PageCount(out)
		if err != nil || n != wantPages[i] {
			t.Fatalf("output %d: %d pages (%v), want %d", i, n, err, wantPages[i])
		}
	}
	if base := filepath.Base(res.Outputs[0]); base != "doc_dividido_1.pdf" {
		t.Fatalf("got %s, want doc_dividido_1.pdf", base)
	}
}

func TestRunOnePerPage(t *testing.T) {
	in := sample(t, 3)

	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "dividido",
		Options: map[string]any{"mode": "each"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Outputs) != 3 {
		t.Fatalf("outputs = %d files, want 3", len(res.Outputs))
	}
	for _, out := range res.Outputs {
		if n, err := pdf.PageCount(out); err != nil || n != 1 {
			t.Fatalf("%s: %d pages (%v), want 1", out, n, err)
		}
	}
}

func TestRunSinglePagesAsGroups(t *testing.T) {
	in := sample(t, 4)
	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "dividido",
		Options: map[string]any{"mode": "ranges", "ranges": "2,4"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Outputs) != 2 {
		t.Fatalf("outputs = %v, want 2", res.Outputs)
	}
}

func TestRunValidatesInput(t *testing.T) {
	in := sample(t, 3)
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil, Suffix: "x"}); err == nil {
		t.Fatal("no inputs must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: []string{in, in}, Suffix: "x"}); err == nil {
		t.Fatal("two inputs must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "x",
		Options: map[string]any{"mode": "ranges", "ranges": "9-9"},
	}); err == nil {
		t.Fatal("out-of-range selection must fail")
	}
}

func TestRunLeavesNoGarbageOnFailure(t *testing.T) {
	in := sample(t, 3)
	_, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "dividido",
		Options: map[string]any{"mode": "ranges", "ranges": "1-2,4-5"},
	})
	if err == nil {
		t.Fatal("invalid second range must fail")
	}
	matches, _ := filepath.Glob(filepath.Join(filepath.Dir(in), "doc_dividido*"))
	if len(matches) != 0 {
		t.Fatalf("failed run left files behind: %v", matches)
	}
}
