// Package office implements the "Office → PDF" tool via LibreOffice.
package office

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pdfutils/internal/apperr"
	"pdfutils/internal/ext"
	"pdfutils/internal/tools"
)

type Tool struct{}

func New() Tool { return Tool{} }

func (Tool) ID() string         { return "office" }
func (Tool) Available() bool    { return ext.Detect(ext.LibreOffice) }
func (Tool) Dependency() string { return ext.LibreOffice }

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) == 0 {
		return tools.Result{}, fmt.Errorf("office: no input files")
	}

	res := tools.Result{Outputs: []string{}}
	var reserved []string
	for _, in := range req.Inputs {
		if err := ctx.Err(); err != nil {
			tools.RemoveQuietly(reserved...)
			return tools.Result{}, apperr.FromContext(fmt.Errorf("office: %w", err))
		}
		if _, err := os.Stat(in); err != nil {
			tools.RemoveQuietly(reserved...)
			return tools.Result{}, fmt.Errorf("office: %w", err)
		}

		// One isolated conversion per document: inputs sharing a base
		// name from different folders would collide on the same
		// <base>.pdf in a shared outdir.
		tmp, err := os.MkdirTemp("", "pdfutils-office-")
		if err != nil {
			tools.RemoveQuietly(reserved...)
			return tools.Result{}, fmt.Errorf("office: %w", err)
		}
		produced, err := convert(ctx, tmp, in)
		if err != nil {
			_ = os.RemoveAll(tmp)
			tools.RemoveQuietly(reserved...)
			return tools.Result{}, err
		}

		// Reserve the final name next to the input, then move the
		// converted file over the empty reservation.
		f, err := tools.ReservePDF(tools.Request{Inputs: []string{in}, Suffix: req.Suffix})
		if err != nil {
			_ = os.RemoveAll(tmp)
			tools.RemoveQuietly(reserved...)
			return tools.Result{}, err
		}
		out := f.Name()
		_ = f.Close()
		reserved = append(reserved, out)

		if err := tools.MoveOver(produced, out); err != nil {
			_ = os.RemoveAll(tmp)
			tools.RemoveQuietly(reserved...)
			return tools.Result{}, fmt.Errorf("office: %w", err)
		}
		_ = os.RemoveAll(tmp)
		res.Outputs = append(res.Outputs, out)
	}
	return res, nil
}

func convert(ctx context.Context, outDir, in string) (string, error) {
	invokeCtx, cancel := context.WithTimeout(ctx, ext.LibreOfficeTimeout)
	defer cancel()
	if _, err := ext.Invoke(invokeCtx, ext.LibreOffice,
		"--headless", "--convert-to", "pdf", "--outdir", outDir, in); err != nil {
		return "", fmt.Errorf("office: %w", err)
	}
	produced := filepath.Join(outDir, strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))+".pdf")
	if _, err := os.Stat(produced); err != nil {
		return "", apperr.Wrap(apperr.ExternalFailed, fmt.Errorf("office: no PDF produced for %s", filepath.Base(in)))
	}
	return produced, nil
}
