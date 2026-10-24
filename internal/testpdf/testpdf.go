// Package testpdf generates the deterministic sample PDFs used by the
// test suites. Written by hand to stay engine-independent: validity is
// asserted with pdfcpu in the tests themselves.
package testpdf

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
)

// Build returns a valid n-page PDF with "Page i" set in Helvetica on
// each page.
func Build(pages int) []byte {
	return build(pages, nil)
}

// BuildWithInfo is Build plus a document information dictionary with
// the given fields (e.g. {"Title": "T", "Author": "A"}).
func BuildWithInfo(pages int, info map[string]string) []byte {
	return build(pages, info)
}

func build(pages int, info map[string]string) []byte {
	var buf bytes.Buffer
	objs := map[int][]byte{}
	offsets := map[int]int{}

	infoID := 0
	if len(info) > 0 {
		infoID = 4 + pages*2
	}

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

	size := 4 + pages*2
	if infoID > 0 {
		keys := make([]string, 0, len(info))
		for k := range info {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var fields []string
		for _, k := range keys {
			fields = append(fields, fmt.Sprintf("/%s (%s)", k, strings.ReplaceAll(info[k], ")", "\\)")))
		}
		objs[infoID] = []byte(fmt.Sprintf("<< /Producer (pdfutils-test) %s >>", strings.Join(fields, " ")))
		size++
	}

	buf.WriteString("%PDF-1.4\n")
	for id := 1; id <= 3+pages*2 || (infoID > 0 && id <= infoID); id++ {
		if objs[id] == nil {
			continue
		}
		offsets[id] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, objs[id])
	}
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", size)
	buf.WriteString("0000000000 65535 f \n")
	for id := 1; id < size; id++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[id])
	}
	trailerDict := fmt.Sprintf("<< /Size %d /Root 1 0 R", size)
	if infoID > 0 {
		trailerDict += fmt.Sprintf(" /Info %d 0 R", infoID)
	}
	fmt.Fprintf(&buf, "trailer\n%s >>\nstartxref\n%d\n%%%%EOF\n", trailerDict, xref)
	return buf.Bytes()
}
