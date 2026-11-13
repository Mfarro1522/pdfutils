// Package organize implements the "organize pages" tool: reorder and
// delete pages through an explicit page order.
package organize

import (
	"context"
	"fmt"
	"strings"

	"pdfutils/internal/apperr"
	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the organize tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "organize" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("organize: need exactly one PDF")
	}
	in := req.Inputs[0]

	order := strings.TrimSpace(req.String("order", ""))
	if order == "" {
		return tools.Result{}, apperr.Wrap(apperr.InvalidSelection, fmt.Errorf("organize: no page order given"))
	}

	pageCount, err := pdf.PageCount(in)
	if err != nil {
		return tools.Result{}, err
	}
	if err := pdf.ValidSelection(pageCount, order); err != nil {
		return tools.Result{}, fmt.Errorf("organize: %w", err)
	}

	return tools.RunToNewFile(req, func(out string) error {
		return pdf.Collect(ctx, in, out, order)
	})
}
