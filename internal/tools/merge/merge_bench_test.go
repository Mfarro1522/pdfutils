package merge

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

// BenchmarkMerge measures the documented budget "merge 10 PDFs of 10
// pages each in < 2 s" (docs/perf-baseline.md). Run with:
//
//	go test ./internal/tools/merge -bench . -benchtime 10x
func BenchmarkMerge(b *testing.B) {
	dir := b.TempDir()
	inputs := make([]string, 10)
	for i := range inputs {
		p := filepath.Join(dir, "in.pdf")
		if i > 0 {
			p = filepath.Join(dir, "in ("+string(rune('0'+i))+").pdf")
		}
		if err := os.WriteFile(p, testpdf.Build(10), 0o644); err != nil {
			b.Fatal(err)
		}
		inputs[i] = p
	}

	tool := New()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		res, err := tool.Run(context.Background(), tools.Request{Inputs: inputs, Suffix: "unido"})
		if err != nil {
			b.Fatal(err)
		}
		if err := os.Remove(res.Outputs[0]); err != nil {
			b.Fatal(err)
		}
	}
}
