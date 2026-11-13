package merge

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

func inputs(t *testing.T, n ...int) []string {
	t.Helper()
	dir := t.TempDir()
	var paths []string
	for i, pages := range n {
		p := filepath.Join(dir, filepath.Join("doc"+string(rune('a'+i))+".pdf"))
		if err := os.WriteFile(p, testpdf.Build(pages), 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, p)
	}
	return paths
}

func TestRunMergesAllPages(t *testing.T) {
	in := inputs(t, 2, 3, 1)

	res, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "unido"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Outputs) != 1 {
		t.Fatalf("outputs = %v, want one", res.Outputs)
	}
	if pages, err := pdf.PageCount(res.Outputs[0]); err != nil || pages != 6 {
		t.Fatalf("page count = %d (%v), want 6", pages, err)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("output not valid: %v", err)
	}
	if want := "doca_unido.pdf"; filepath.Base(res.Outputs[0]) != want {
		t.Fatalf("got %s, want %s", res.Outputs[0], want)
	}
}

func TestRunNeedsTwoPDFs(t *testing.T) {
	in := inputs(t, 3)
	if _, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "unido"}); err == nil {
		t.Fatal("one input must fail")
	}
}

func TestRunRemovesReservationOnError(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.pdf")
	if err := os.WriteFile(bad, []byte("not a pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	in := inputs(t, 2)
	_, err := New().Run(context.Background(), tools.Request{Inputs: append(in, bad), Suffix: "unido"})
	if err == nil {
		t.Fatal("invalid input must fail")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(in[0]), "doca_unido.pdf")); !os.IsNotExist(err) {
		t.Fatal("failed run must not leave an empty output behind")
	}
}

func TestRunNeverOverwrites(t *testing.T) {
	in := inputs(t, 2, 2)
	first, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "unido"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "unido"})
	if err != nil {
		t.Fatal(err)
	}
	if first.Outputs[0] == second.Outputs[0] {
		t.Fatal("second run must get a distinct name")
	}
}
