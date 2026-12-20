// Package office implements the "Office → PDF" tool. Each document goes
// to the ArtCraft CLI that reads its format when one is installed, and
// to LibreOffice otherwise.
package office

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"pdfutils/internal/apperr"
	"pdfutils/internal/ext"
	"pdfutils/internal/tools"
)

// artCraft maps each ArtCraft CLI to the input formats it reads
// (lower-case extensions). Only formats each app documents or was seen
// to convert are listed; anything else falls back to LibreOffice.
var artCraft = []struct {
	bin  string
	exts []string
}{
	{ext.WordCraft, []string{".doc", ".docx", ".docm", ".dotx", ".odt", ".rtf"}},
	{ext.GridCraft, []string{".xls", ".xlsx", ".xlsm", ".ods", ".csv", ".tsv"}},
	{ext.DeckCraft, []string{".pptx", ".ppsx", ".potx", ".deckcraft"}},
}

type Tool struct{}

func New() Tool { return Tool{} }

func (Tool) ID() string { return "office" }

// Available reports whether LibreOffice or any ArtCraft CLI is installed.
func (Tool) Available() bool {
	if ext.Detect(ext.LibreOffice) {
		return true
	}
	for _, c := range artCraft {
		if ext.Detect(c.bin) {
			return true
		}
	}
	return false
}

func (Tool) Dependency() string { return ext.LibreOffice + " / ArtCraft" }

// converterFor picks the binary that converts in: the installed ArtCraft
// CLI that reads its format, else LibreOffice. It fails with
// DependencyMissing when neither is installed for that format.
func converterFor(in string) (string, error) {
	e := strings.ToLower(filepath.Ext(in))
	for _, c := range artCraft {
		if slices.Contains(c.exts, e) && ext.Detect(c.bin) {
			return c.bin, nil
		}
	}
	if ext.Detect(ext.LibreOffice) {
		return ext.LibreOffice, nil
	}
	return "", apperr.Wrap(apperr.DependencyMissing,
		fmt.Errorf("office: no installed converter reads %s; install LibreOffice", filepath.Base(in)))
}

func (Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	if len(req.Inputs) == 0 {
		return tools.Result{}, fmt.Errorf("office: no input files")
	}

	// Resolve every converter first so a batch with an unreadable format
	// fails before converting anything.
	bins := make([]string, len(req.Inputs))
	for i, in := range req.Inputs {
		bin, err := converterFor(in)
		if err != nil {
			return tools.Result{}, err
		}
		bins[i] = bin
	}

	res := tools.Result{Outputs: []string{}}
	var reserved []string
	for i, in := range req.Inputs {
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
		produced, err := convert(ctx, bins[i], tmp, in)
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

// convert writes <outDir>/<base>.pdf from in with bin and returns its path.
func convert(ctx context.Context, bin, outDir, in string) (string, error) {
	produced := filepath.Join(outDir, strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))+".pdf")
	timeout, args := ext.ArtCraftTimeout, []string{"convert", in, produced}
	if bin == ext.LibreOffice {
		timeout, args = ext.LibreOfficeTimeout, []string{"--headless", "--convert-to", "pdf", "--outdir", outDir, in}
	}
	invokeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if _, err := ext.Invoke(invokeCtx, bin, args...); err != nil {
		return "", fmt.Errorf("office: %w", err)
	}
	if _, err := os.Stat(produced); err != nil {
		return "", apperr.Wrap(apperr.ExternalFailed, fmt.Errorf("office: no PDF produced for %s", filepath.Base(in)))
	}
	return produced, nil
}
