// Package extract implements the "extract pages" tool: pulls the
// selected pages into a new PDF, keeping the original order.
package extract

import (
	"context"
	"fmt"
	"strings"

	"pdfutils/internal/apperr"
	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the extract tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "extract" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("extract: need exactly one PDF")
	}
	in := req.Inputs[0]

	pages := strings.TrimSpace(req.String("pages", ""))
	if pages == "" {
		return tools.Result{}, apperr.Wrap(apperr.InvalidSelection, fmt.Errorf("extract: no pages selected"))
	}
	pageCount, err := pdf.PageCount(in)
	if err != nil {
		return tools.Result{}, err
	}
	if err := pdf.ValidSelection(pageCount, pages); err != nil {
		return tools.Result{}, fmt.Errorf("extract: %w", err)
	}

	return tools.RunToNewFile(req, func(out string) error {
		return pdf.Collect(ctx, in, out, pages)
	})
}
