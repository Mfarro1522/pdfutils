// Command gen-testdata writes the sample PDFs used by the Go tests.
// Run from the repo root: go run ./scripts/gen-testdata
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"pdfutils/internal/testpdf"
)

func main() {
	pages := flag.Int("pages", 3, "number of pages")
	out := flag.String("out", filepath.Join("testdata", "sample.pdf"), "output path")
	flag.Parse()

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "gen-testdata:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, testpdf.Build(*pages), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen-testdata:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d pages)\n", *out, *pages)
}
