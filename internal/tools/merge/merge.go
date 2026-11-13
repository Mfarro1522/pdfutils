// Package merge implements the "merge PDFs" tool.
package merge

import (
	"context"
	"fmt"

	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the merge tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "merge" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) < 2 {
		return tools.Result{}, fmt.Errorf("merge: need at least two PDFs")
	}
	return tools.RunToNewFile(req, func(out string) error {
		return pdf.Merge(ctx, req.Inputs, out)
	})
}
