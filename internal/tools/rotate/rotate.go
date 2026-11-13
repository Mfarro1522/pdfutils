// Package rotate implements the "rotate PDF" tool.
package rotate

import (
	"context"
	"fmt"

	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the rotate tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "rotate" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("rotate: need exactly one PDF")
	}
	in := req.Inputs[0]

	angle := req.Int("angle", 90)
	switch angle {
	case 90, 180, 270:
	default:
		return tools.Result{}, fmt.Errorf("rotate: angle must be 90, 180 or 270")
	}

	pages := req.String("pages", "")
	if pages != "" {
		pageCount, err := pdf.PageCount(in)
		if err != nil {
			return tools.Result{}, err
		}
		if err := pdf.ValidSelection(pageCount, pages); err != nil {
			return tools.Result{}, fmt.Errorf("rotate: %w", err)
		}
	}

	return tools.RunToNewFile(req, func(out string) error {
		return pdf.Rotate(ctx, in, out, angle, pages)
	})
}
