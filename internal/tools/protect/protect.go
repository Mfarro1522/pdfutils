// Package protect implements the "protect PDF" tool (AES-256
// encryption with user and/or owner password).
package protect

import (
	"context"
	"fmt"

	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the protect tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "protect" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("protect: need exactly one PDF")
	}
	userPw := req.String("userPw", "")
	ownerPw := req.String("ownerPw", "")
	if userPw == "" && ownerPw == "" {
		return tools.Result{}, fmt.Errorf("protect: set at least one password")
	}
	// pdfcpu requires an owner password; a single password acts as both.
	if ownerPw == "" {
		ownerPw = userPw
	}

	return tools.RunToNewFile(req, func(out string) error {
		return pdf.Encrypt(ctx, req.Inputs[0], out, userPw, ownerPw)
	})
}
