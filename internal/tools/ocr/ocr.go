// Package ocr implements the "OCR" tool via Tesseract: turns image files
// (PNG, JPG, TIFF) or a scanned PDF into a PDF with a searchable text
// layer. For a PDF, the frontend renders the pages that lack text with
// pdf.js and hands them over one at a time (see AddPage).
package ocr

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"pdfutils/internal/apperr"
	"pdfutils/internal/ext"
	"pdfutils/internal/pdf"
	"pdfutils/internal/spool"
	"pdfutils/internal/tools"
)

// Tool runs Tesseract; jobs holds the pages of a PDF being processed.
type Tool struct {
	jobs *spool.Store
}

// New returns the ocr tool.
func New(jobs *spool.Store) *Tool { return &Tool{jobs: jobs} }

func (*Tool) ID() string         { return "ocr" }
func (*Tool) Available() bool    { return ext.Detect(ext.Tesseract) }
func (*Tool) Dependency() string { return ext.Tesseract }

// AddPage recognizes one page of a PDF job, rendered as an image at the
// given resolution, and leaves its searchable PDF in the job's folder.
// It runs Tesseract right away so the UI's progress reflects real work.
func (t *Tool) AddPage(ctx context.Context, job string, index, dpi int, lang string, image []byte) error {
	if err := ctx.Err(); err != nil {
		return apperr.FromContext(fmt.Errorf("ocr: %w", err))
	}
	dir, err := t.jobs.Dir(job)
	if err != nil {
		return fmt.Errorf("ocr: %w", err)
	}
	if index < 1 || dpi < 1 || len(image) == 0 {
		return fmt.Errorf("ocr: invalid page %d", index)
	}
	img := pageBase(dir, index) + ".jpg"
	if err := os.WriteFile(img, image, 0o600); err != nil {
		return fmt.Errorf("ocr: %w", err)
	}
	defer func() { _ = os.Remove(img) }()

	invokeCtx, cancel := context.WithTimeout(ctx, ext.TesseractTimeout)
	defer cancel()
	out, err := ext.Invoke(invokeCtx, ext.Tesseract, img, pageBase(dir, index),
		"--dpi", strconv.Itoa(dpi), "-l", language(lang), "pdf")
	if err != nil {
		_ = os.Remove(pageBase(dir, index) + ".pdf")
		return fmt.Errorf("ocr: %w", err)
	}
	// Tesseract exits with 0 when an incomplete install keeps it from
	// writing the PDF; only its output tells why.
	if _, err := os.Stat(pageBase(dir, index) + ".pdf"); err != nil {
		return apperr.Wrap(apperr.ExternalFailed, fmt.Errorf("ocr: no PDF produced for page %d: %s", index, strings.TrimSpace(out)))
	}
	return nil
}

func (t *Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) == 0 {
		return tools.Result{}, fmt.Errorf("ocr: no input files")
	}
	if err := ctx.Err(); err != nil {
		return tools.Result{}, apperr.FromContext(fmt.Errorf("ocr: %w", err))
	}
	if job := req.String("job", ""); job != "" {
		defer t.jobs.End(job)
		return runPDFJob(ctx, req, job, t.jobs)
	}
	return runImages(ctx, req)
}

// runPDFJob assembles the output of a PDF job: the pages recognized by
// AddPage plus, untouched, the original pages that already had text, so
// born-digital pages keep their vector quality.
func runPDFJob(ctx context.Context, req tools.Request, job string, jobs *spool.Store) (tools.Result, error) {
	dir, err := jobs.Dir(job)
	if err != nil {
		return tools.Result{}, fmt.Errorf("ocr: %w", err)
	}
	total := req.Int("pages", 0)
	if total < 1 {
		return tools.Result{}, fmt.Errorf("ocr: no pages")
	}

	pages := make([]string, 0, total)
	recognized := 0
	for i := 1; i <= total; i++ {
		if err := ctx.Err(); err != nil {
			return tools.Result{}, apperr.FromContext(fmt.Errorf("ocr: %w", err))
		}
		page := pageBase(dir, i) + ".pdf"
		if _, err := os.Stat(page); err == nil {
			recognized++
		} else if err := pdf.Collect(ctx, req.Inputs[0], page, strconv.Itoa(i)); err != nil {
			return tools.Result{}, fmt.Errorf("ocr: %w", err)
		}
		pages = append(pages, page)
	}
	if recognized == 0 {
		return tools.Result{}, fmt.Errorf("ocr: no page needed recognition")
	}
	return writeOutput(ctx, req, pages)
}

func runImages(ctx context.Context, req tools.Request) (tools.Result, error) {
	for _, in := range req.Inputs {
		switch strings.ToLower(filepath.Ext(in)) {
		case ".png", ".jpg", ".jpeg", ".tif", ".tiff":
		default:
			return tools.Result{}, apperr.Wrap(apperr.UnsupportedFile, fmt.Errorf("ocr: %s is not an image file", filepath.Base(in)))
		}
		if _, err := os.Stat(in); err != nil {
			return tools.Result{}, fmt.Errorf("ocr: %w", err)
		}
	}
	lang := language(req.String("lang", ""))

	tmp, err := os.MkdirTemp("", "pdfutils-ocr-")
	if err != nil {
		return tools.Result{}, fmt.Errorf("ocr: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	// One searchable PDF per image; they are merged into a single
	// output at the end.
	var pages []string
	for i, in := range req.Inputs {
		if err := ctx.Err(); err != nil {
			return tools.Result{}, apperr.FromContext(fmt.Errorf("ocr: %w", err))
		}
		base := pageBase(tmp, i+1)
		invokeCtx, cancel := context.WithTimeout(ctx, ext.TesseractTimeout)
		out, err := ext.Invoke(invokeCtx, ext.Tesseract, in, base, "-l", lang, "pdf")
		cancel()
		if err != nil {
			return tools.Result{}, fmt.Errorf("ocr: %w", err)
		}
		produced := base + ".pdf"
		if _, err := os.Stat(produced); err != nil {
			return tools.Result{}, apperr.Wrap(apperr.ExternalFailed, fmt.Errorf("ocr: no PDF produced for %s: %s", filepath.Base(in), strings.TrimSpace(out)))
		}
		pages = append(pages, produced)
	}
	return writeOutput(ctx, req, pages)
}

// writeOutput reserves the final name next to the first input and fills
// it with the given one-page PDFs.
func writeOutput(ctx context.Context, req tools.Request, pages []string) (tools.Result, error) {
	f, err := tools.ReservePDF(req)
	if err != nil {
		return tools.Result{}, err
	}
	out := f.Name()
	_ = f.Close()

	if len(pages) == 1 {
		if err := tools.MoveOver(pages[0], out); err != nil {
			tools.RemoveQuietly(out)
			return tools.Result{}, fmt.Errorf("ocr: %w", err)
		}
		return tools.Result{Outputs: []string{out}}, nil
	}
	if err := pdf.Merge(ctx, pages, out); err != nil {
		tools.RemoveQuietly(out)
		return tools.Result{}, fmt.Errorf("ocr: %w", err)
	}
	return tools.Result{Outputs: []string{out}}, nil
}

func pageBase(dir string, index int) string {
	return filepath.Join(dir, fmt.Sprintf("page-%05d", index))
}

func language(lang string) string {
	if lang == "" {
		return "spa"
	}
	return lang
}
