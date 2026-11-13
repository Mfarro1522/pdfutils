// Package images implements the images→PDF half of the "PDF ↔ images"
// tool. PDF→images renders in the frontend with pdf.js and is saved
// through the app's SaveImage binding instead of this tool.
package images

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"pdfutils/internal/apperr"
	"pdfutils/internal/fsout"
	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the images tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "images" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) == 0 {
		return tools.Result{}, fmt.Errorf("images: no image files")
	}
	if err := ctx.Err(); err != nil {
		return tools.Result{}, apperr.FromContext(err)
	}
	for _, in := range req.Inputs {
		switch strings.ToLower(filepath.Ext(in)) {
		case ".jpg", ".jpeg", ".png":
		default:
			return tools.Result{}, apperr.Wrap(apperr.UnsupportedFile, fmt.Errorf("images: %s is not a JPG or PNG file", filepath.Base(in)))
		}
	}

	// The output name derives from the first input; give PDFs a .pdf
	// extension regardless of the image extension. The reserved
	// descriptor stays open and pdfcpu writes through it, so the name
	// can never be swapped for a symlink between reserve and write.
	f, err := fsout.CreateExt(req.Inputs, req.Suffix, ".pdf")
	if err != nil {
		return tools.Result{}, err
	}
	out := f.Name()

	if err := pdf.ImportImages(ctx, req.Inputs, f); err != nil {
		_ = f.Close()
		tools.RemoveQuietly(out)
		return tools.Result{}, err
	}
	if err := f.Close(); err != nil {
		tools.RemoveQuietly(out)
		return tools.Result{}, fmt.Errorf("images: write %s: %w", out, err)
	}
	return tools.Result{Outputs: []string{out}}, nil
}
