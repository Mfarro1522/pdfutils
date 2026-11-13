// Package watermark implements the "add watermark" tool: a big
// semi-transparent text stamp over the content, diagonal by default.
package watermark

import (
	"context"
	"fmt"
	"strings"

	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the watermark tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "watermark" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("watermark: need exactly one PDF")
	}
	in := req.Inputs[0]

	text := strings.TrimSpace(req.String("text", ""))
	if text == "" {
		return tools.Result{}, fmt.Errorf("watermark: no text given")
	}
	opacity := req.Float("opacity", 0.15)
	if opacity < 0 || opacity > 1 {
		return tools.Result{}, fmt.Errorf("watermark: opacity must be between 0 and 1")
	}
	scale := req.Float("scale", 0.5)
	if scale <= 0 || scale > 1 {
		scale = 0.5
	}

	// pdfcpu stamp descriptor: a big diagonal stamp by default, or a
	// centered horizontal one.
	desc := fmt.Sprintf("opacity:%g, scalefactor:%g", opacity, scale)
	if req.Bool("diagonal", true) {
		desc += ", diagonal:1"
	} else {
		desc += ", position:c, rotation:0"
	}

	return tools.RunToNewFile(req, func(out string) error {
		return pdf.AddTextStamp(ctx, in, out, text, desc, "")
	})
}
