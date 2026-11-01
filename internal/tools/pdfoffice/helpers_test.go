package pdfoffice

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"image"
	"image/png"
	"io"
	"strings"
	"testing"
	"unicode/utf8"
)

const (
	leftEdge  = 72.0
	rightEdge = 540.0
	bodySize  = 12.0
	pitch     = 14.4
)

// run places text with a width proportional to its length.
func run(text string, x, y, size float64) Run {
	return Run{Text: text, X: x, Y: y, Width: 0.5 * size * float64(utf8.RuneCountInString(text)), Size: size, Font: "Times-Roman"}
}

// fullLine stretches a line of body text between both margins, as a line
// that wrapped by itself.
func fullLine(text string, y float64) Run {
	return fullFrom(text, leftEdge, y)
}

func fullFrom(text string, x, y float64) Run {
	r := run(text, x, y, bodySize)
	r.Width = rightEdge - x
	return r
}

// filler is text long enough to look like a wrapped line of the given width.
func filler(words int) string {
	return strings.TrimSpace(strings.Repeat("palabra ", words))
}

// bodyLines returns n wrapped lines, ending the last one with a period.
func bodyLines(y float64, n int) []Run {
	runs := make([]Run, 0, n)
	for i := range n {
		text := filler(9)
		if i == n-1 {
			text += "."
		}
		runs = append(runs, fullLine(text, y+float64(i)*pitch))
	}
	return runs
}

func letter(runs ...Run) Page {
	return Page{Width: 612, Height: 792, Runs: runs}
}

func concat(groups ...[]Run) []Run {
	var out []Run
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

func paraText(p *para) string {
	var b strings.Builder
	for _, s := range p.spans() {
		b.WriteString(s.text)
	}
	return b.String()
}

// textParas lists the text paragraphs of a document.
func textParas(doc *document) []*para {
	var out []*para
	for _, p := range doc.paras {
		if p.figure == nil {
			out = append(out, p)
		}
	}
	return out
}

func findPara(t *testing.T, doc *document, prefix string) *para {
	t.Helper()
	for _, p := range textParas(doc) {
		if strings.HasPrefix(paraText(p), prefix) {
			return p
		}
	}
	t.Fatalf("no paragraph starts with %q in %q", prefix, allText(doc))
	return nil
}

func allText(doc *document) []string {
	var out []string
	for _, p := range textParas(doc) {
		out = append(out, paraText(p))
	}
	return out
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// unpack checks an Office package and returns its XML parts: all of them
// well formed, and none in the combination LibreOffice refuses to read.
func unpack(t *testing.T, data []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if zr.File[0].Name != "[Content_Types].xml" {
		t.Errorf("first entry = %s", zr.File[0].Name)
	}
	parts := map[string]string{}
	for _, f := range zr.File {
		if f.Method == zip.Store && f.Flags&0x8 != 0 {
			t.Errorf("%s is stored with a data descriptor", f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(f.Name, ".xml") || strings.HasSuffix(f.Name, ".rels") {
			wellFormed(t, f.Name, content)
		}
		parts[f.Name] = string(content)
	}
	return parts
}

func wellFormed(t *testing.T, name string, content []byte) {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(content))
	for {
		if _, err := dec.Token(); err != nil {
			if !errors.Is(err, io.EOF) {
				t.Errorf("%s: %v", name, err)
			}
			return
		}
	}
}

func docxParts(t *testing.T, pages ...Page) map[string]string {
	t.Helper()
	var b bytes.Buffer
	if err := writeDOCX(&b, pages); err != nil {
		t.Fatal(err)
	}
	return unpack(t, b.Bytes())
}

func pptxParts(t *testing.T, pages ...Page) map[string]string {
	t.Helper()
	var b bytes.Buffer
	if err := writePPTX(&b, pages); err != nil {
		t.Fatal(err)
	}
	return unpack(t, b.Bytes())
}
