// Command gen-testdata writes the sample PDFs used by the Go tests.
// Run from the repo root: go run ./scripts/gen-testdata
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// buildPDF returns a valid n-page PDF with "Page i" set in Helvetica
// on each page. Written by hand to keep testdata deterministic and
// free of engine quirks; the tests assert validity with pdfcpu.
func buildPDF(pages int) []byte {
	var buf bytes.Buffer
	objs := map[int][]byte{}
	offsets := map[int]int{}

	kids := bytes.Buffer{}
	for i := 0; i < pages; i++ {
		if i > 0 {
			kids.WriteByte(' ')
		}
		fmt.Fprintf(&kids, "%d 0 R", 3+i*2)
	}
	objs[1] = []byte("<< /Type /Catalog /Pages 2 0 R >>")
	objs[2] = []byte(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids.String(), pages))
	for i := 0; i < pages; i++ {
		page, content := 3+i*2, 4+i*2
		objs[page] = []byte(fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] "+
				"/Resources << /Font << /F1 %d 0 R >> >> /Contents %d 0 R >>",
			3+pages*2, content))
		stream := fmt.Sprintf("BT /F1 24 Tf 72 760 Td (Page %d) Tj ET", i+1)
		objs[content] = []byte(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	}
	objs[3+pages*2] = []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")

	buf.WriteString("%PDF-1.4\n")
	for id := 1; id <= 3+pages*2; id++ {
		offsets[id] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, objs[id])
	}
	xref := buf.Len()
	size := 3 + pages*2 + 1
	fmt.Fprintf(&buf, "xref\n0 %d\n", size)
	buf.WriteString("0000000000 65535 f \n")
	for id := 1; id < size; id++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", size, xref)
	return buf.Bytes()
}

func main() {
	pages := flag.Int("pages", 3, "number of pages")
	out := flag.String("out", filepath.Join("testdata", "sample.pdf"), "output path")
	flag.Parse()

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "gen-testdata:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, buildPDF(*pages), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen-testdata:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d pages)\n", *out, *pages)
}
