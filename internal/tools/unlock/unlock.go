// Package unlock implements the "unlock PDF" tool: removes the
// password protection when the user supplies a valid one.
package unlock

import (
	"context"
	"fmt"

	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the unlock tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "unlock" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("unlock: need exactly one PDF")
	}
	pw := req.String("password", "")
	if pw == "" {
		return tools.Result{}, fmt.Errorf("unlock: no password given")
	}

	return tools.RunToNewFile(req, func(out string) error {
		return pdf.Decrypt(ctx, req.Inputs[0], out, pw)
	})
}
