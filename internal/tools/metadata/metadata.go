// Package metadata implements the "metadata" tool: view, set or clear
// the document properties of a PDF. Standard fields (Title, Author…)
// are written with their standard names; a scrubbed file keeps neither
// Info dictionary entries nor XMP metadata.
package metadata

import (
	"context"
	"fmt"
	"strings"

	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

func New() Tool { return Tool{} }

func (Tool) ID() string      { return "metadata" }
func (Tool) Available() bool { return true }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("metadata: need exactly one PDF")
	}
	in := req.Inputs[0]

	switch mode := req.String("mode", "get"); mode {
	case "get":
		props, err := pdf.InfoDict(ctx, in)
		if err != nil {
			return tools.Result{}, err
		}
		info := make(map[string]any, len(props))
		for k, v := range props {
			info[k] = v
		}
		return tools.Result{Info: info}, nil

	case "set":
		props := map[string]string{}
		for _, key := range []string{"title", "author", "subject", "keywords"} {
			if v := strings.TrimSpace(req.String(key, "")); v != "" {
				props[key] = v
			}
		}
		if len(props) == 0 {
			return tools.Result{}, fmt.Errorf("metadata: nothing to set")
		}
		return tools.RunToNewFile(req, func(out string) error {
			return pdf.SetProperties(ctx, in, out, props)
		})

	case "clear":
		return tools.RunToNewFile(req, func(out string) error {
			return pdf.ClearProperties(ctx, in, out)
		})
	default:
		return tools.Result{}, fmt.Errorf("metadata: unknown mode %q", mode)
	}
}
