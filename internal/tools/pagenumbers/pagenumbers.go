// Package pagenumbers implements the "page numbers" tool via a text
// stamp with pdfcpu's %p/%P page counters.
package pagenumbers

import (
	"context"
	"fmt"

	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the page-numbers tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "pagenumbers" }
func (Tool) Available() bool { return true }

// position maps UI positions to pdfcpu anchors.
var positions = map[string]string{
	"bottom-center": "bc",
	"bottom-right":  "br",
	"bottom-left":   "bl",
	"top-center":    "tc",
	"top-right":     "tr",
	"top-left":      "tl",
}

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("page numbers: need exactly one PDF")
	}
	in := req.Inputs[0]

	format := req.String("format", "n")
	var text string
	switch format {
	case "n":
		text = "%p"
	case "n-of-total":
		text = "%p / %P"
	default:
		return tools.Result{}, fmt.Errorf("page numbers: unknown format %q", format)
	}
	if start := req.Int("start", 1); start > 1 {
		// pdfcpu's %p accepts a numeric offset appended to the tag.
		text = fmt.Sprintf("%%p%d", start-1) + text[2:]
	}

	pos, ok := positions[req.String("position", "bottom-center")]
	if !ok {
		return tools.Result{}, fmt.Errorf("page numbers: unknown position")
	}
	desc := fmt.Sprintf("position:%s, points:11, offset:0 18", pos)
	if pos[0] == 't' {
		desc = fmt.Sprintf("position:%s, points:11, offset:0 -18", pos)
	}

	return tools.RunToNewFile(req, func(out string) error {
		return pdf.AddTextStamp(ctx, in, out, text, desc, "")
	})
}
