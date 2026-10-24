// Package ocr implements the "OCR" tool via Tesseract: turns image
// files (PNG, JPG, TIFF) into a PDF with a searchable text layer.
package ocr

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pdfutils/internal/ext"
	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the ocr tool.
func New() Tool { return Tool{} }

func (Tool) ID() string         { return "ocr" }
func (Tool) Available() bool    { return ext.Detect(ext.Tesseract) }
func (Tool) Dependency() string { return ext.Tesseract }

func (Tool) Run(req tools.Request) (tools.Result, error) {
	if len(req.Inputs) == 0 {
		return tools.Result{}, fmt.Errorf("ocr: no image files")
	}
	for _, in := range req.Inputs {
		switch strings.ToLower(filepath.Ext(in)) {
		case ".png", ".jpg", ".jpeg", ".tif", ".tiff":
		default:
			return tools.Result{}, fmt.Errorf("ocr: %s is not an image file", filepath.Base(in))
		}
	}
	lang := req.String("lang", "spa")
	if lang == "" {
		lang = "spa"
	}

	tmp, err := os.MkdirTemp("", "pdfutils-ocr-")
	if err != nil {
		return tools.Result{}, fmt.Errorf("ocr: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	// One searchable PDF per image; they are merged into a single
	// output at the end.
	var pages []string
	for i, in := range req.Inputs {
		base := filepath.Join(tmp, fmt.Sprintf("page-%d", i+1))
		if _, err := ext.Invoke(ext.Tesseract, in, base, "-l", lang, "pdf"); err != nil {
			return tools.Result{}, fmt.Errorf("ocr: %w", err)
		}
		produced := base + ".pdf"
		if _, err := os.Stat(produced); err != nil {
			return tools.Result{}, fmt.Errorf("ocr: no PDF produced for %s", filepath.Base(in))
		}
		pages = append(pages, produced)
	}

	f, err := tools.ReservePDF(req)
	if err != nil {
		return tools.Result{}, err
	}
	out := f.Name()
	_ = f.Close()

	if len(pages) == 1 {
		if err := moveOver(pages[0], out); err != nil {
			tools.RemoveQuietly(out)
			return tools.Result{}, fmt.Errorf("ocr: %w", err)
		}
		return tools.Result{Outputs: []string{out}}, nil
	}
	if err := pdf.Merge(pages, out); err != nil {
		tools.RemoveQuietly(out)
		return tools.Result{}, fmt.Errorf("ocr: %w", err)
	}
	return tools.Result{Outputs: []string{out}}, nil
}

// moveOver renames src onto dst (the caller's empty reservation);
// falls back to copy+remove across filesystems.
func moveOver(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}
