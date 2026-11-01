package pdfoffice

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const xmlHeader = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"

// Fixed stamp: ZIP has no "no date", and date zero is invalid for some
// readers. It also keeps the output free of when it was converted.
var zipEpoch = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// opcWriter writes an Office package: a ZIP of XML parts and media.
type opcWriter struct {
	zw *zip.Writer
}

func newOPCWriter(w io.Writer) *opcWriter {
	return &opcWriter{zw: zip.NewWriter(w)}
}

func (o *opcWriter) close() error {
	return o.zw.Close()
}

// xmlPart writes a compressed XML part with the standard declaration.
func (o *opcWriter) xmlPart(name, content string) error {
	w, err := o.zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: zipEpoch})
	if err != nil {
		return fmt.Errorf("pdfoffice: %s: %w", name, err)
	}
	if _, err := io.WriteString(w, xmlHeader+content); err != nil {
		return fmt.Errorf("pdfoffice: %s: %w", name, err)
	}
	return nil
}

// mediaPart copies a file from disk, which keeps memory flat with many
// large pages. PNG and JPEG hardly compress, yet the entry must not be
// stored raw: a streamed zip.Store entry carries a data descriptor, a
// combination LibreOffice (among others) refuses to read.
func (o *opcWriter) mediaPart(name, path string) error {
	in, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("pdfoffice: %s: %w", name, err)
	}
	defer func() { _ = in.Close() }()
	w, err := o.zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: zipEpoch})
	if err != nil {
		return fmt.Errorf("pdfoffice: %s: %w", name, err)
	}
	if _, err := io.Copy(w, in); err != nil {
		return fmt.Errorf("pdfoffice: %s: %w", name, err)
	}
	return nil
}

// xmlPartData is the name and content of one XML part.
type xmlPartData struct {
	name, content string
}

func (o *opcWriter) xmlParts(parts []xmlPartData) error {
	for _, part := range parts {
		if err := o.xmlPart(part.name, part.content); err != nil {
			return err
		}
	}
	return nil
}

// esc escapes text for use in XML content or attribute values.
func esc(s string) string {
	var b bytes.Buffer
	// Writing to a bytes.Buffer cannot fail.
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// relationship is one entry of a .rels part.
type relationship struct {
	id, kind, target string
}

const (
	relOfficeDocument = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
	relImage          = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image"
	relStyles         = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles"
	relNumbering      = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering"
	relSettings       = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/settings"
	relHeader         = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/header"
	relFooter         = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer"
	relSlide          = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/slide"
	relSlideMaster    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideMaster"
	relSlideLayout    = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout"
	relTheme          = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/theme"
)

func relsXML(rels []relationship) string {
	var b strings.Builder
	b.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for _, r := range rels {
		fmt.Fprintf(&b, `<Relationship Id="%s" Type="%s" Target="%s"/>`, r.id, r.kind, esc(r.target))
	}
	b.WriteString(`</Relationships>`)
	return b.String()
}

// override declares the content type of one part.
type override struct {
	part, contentType string
}

func contentTypesXML(overrides []override) string {
	var b strings.Builder
	b.WriteString(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`)
	b.WriteString(`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`)
	b.WriteString(`<Default Extension="xml" ContentType="application/xml"/>`)
	b.WriteString(`<Default Extension="png" ContentType="image/png"/>`)
	b.WriteString(`<Default Extension="jpg" ContentType="image/jpeg"/>`)
	for _, o := range overrides {
		fmt.Fprintf(&b, `<Override PartName="%s" ContentType="%s"/>`, o.part, o.contentType)
	}
	b.WriteString(`</Types>`)
	return b.String()
}

func mediaName(path string, n int) string {
	return fmt.Sprintf("image%d%s", n, filepath.Ext(path))
}

// emu converts points to English Metric Units, DrawingML's coordinates.
func emu(points float64) int64 {
	return int64(points*12700 + 0.5)
}

// twips converts points to twentieths of a point, Word's coordinates.
func twips(points float64) int {
	return int(points*20 + 0.5)
}
