// Package compress implements the "compress PDF" tool: pdfcpu
// optimization, with Ghostscript as an optional stronger engine.
package compress

import (
	"fmt"
	"os"

	"pdfutils/internal/ext"
	"pdfutils/internal/pdf"
	"pdfutils/internal/tools"
)

type Tool struct{}

// New returns the compress tool.
func New() Tool { return Tool{} }

func (Tool) ID() string      { return "compress" }
func (Tool) Available() bool { return true }

func (Tool) Run(req tools.Request) (tools.Result, error) {
	if len(req.Inputs) != 1 {
		return tools.Result{}, fmt.Errorf("compress: need exactly one PDF")
	}
	in := req.Inputs[0]
	engine := req.String("engine", "pdfcpu")

	before, err := fileSize(in)
	if err != nil {
		return tools.Result{}, err
	}

	var res tools.Result
	switch engine {
	case "pdfcpu":
		res, err = tools.RunToNewFile(req, func(out string) error {
			return pdf.Optimize(in, out)
		})
	case "gs":
		res, err = tools.RunToNewFile(req, func(out string) error {
			return compressWithGhostscript(in, out, req.String("level", "ebook"))
		})
	default:
		return tools.Result{}, fmt.Errorf("compress: unknown engine %q", engine)
	}
	if err != nil {
		return tools.Result{}, err
	}

	after, err := fileSize(res.Outputs[0])
	if err != nil {
		return tools.Result{}, err
	}
	res.Info = map[string]any{
		"engine":      engine,
		"beforeBytes": before,
		"afterBytes":  after,
	}
	return res, nil
}

func compressWithGhostscript(in, out, level string) error {
	switch level {
	case "screen", "ebook", "printer", "prepress":
	default:
		return fmt.Errorf("compress: unknown Ghostscript level %q", level)
	}
	if !ext.Detect(ext.Ghostscript) {
		return fmt.Errorf("compress: Ghostscript (%s) is not installed", ext.Ghostscript)
	}
	_, err := ext.Invoke(ext.Ghostscript,
		"-sDEVICE=pdfwrite",
		"-dCompatibilityLevel=1.5",
		fmt.Sprintf("-dPDFSETTINGS=/%s", level),
		"-dNOPAUSE", "-dQUIET", "-dBATCH",
		fmt.Sprintf("-sOutputFile=%s", out),
		in,
	)
	return err
}

func fileSize(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("compress: stat %s: %w", path, err)
	}
	return fi.Size(), nil
}
