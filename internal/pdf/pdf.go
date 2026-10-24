// Package pdf adapts pdfcpu. It is the only package allowed to import
// it, so the rest of the code stays independent of the PDF engine.
//
// Every call passes an explicit stateless configuration: pdfcpu's
// default configuration reads and writes a config file in the user's
// config directory and panics when it cannot (read-only dir, corrupt
// file), and the app must keep working in that situation.
package pdf

import (
	"context"
	"fmt"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// newConfig returns an isolated, stateless configuration: no user
// config on disk, no user fonts, no network access.
func newConfig() *model.Configuration {
	conf, err := api.LoadConfiguration(api.ConfigurationOptions{Mode: api.ConfigurationModeStateless})
	if err != nil {
		// Unreachable for the stateless mode; fall back defensively.
		conf = model.NewStatelessConfiguration()
	}
	conf.Offline = true
	return conf
}

// recoverPanic converts an engine panic into an error: a corrupt PDF
// or an unexpected pdfcpu failure must never crash the app.
func recoverPanic(op string, errp *error) {
	if r := recover(); r != nil {
		*errp = fmt.Errorf("pdf: %s: engine panic: %v", op, r)
	}
}

// PageCount returns the number of pages of the PDF at path.
func PageCount(path string) (count int, err error) {
	defer recoverPanic("page count", &err)

	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("pdf: open %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	n, err := api.PageCount(context.Background(), f, newConfig())
	if err != nil {
		return 0, fmt.Errorf("pdf: page count %s: %w", path, err)
	}
	return n, nil
}

// Validate reports whether path holds a well-formed PDF.
func Validate(path string) (err error) {
	defer recoverPanic("validate", &err)

	if err := api.ValidateFile(context.Background(), path, newConfig(), nil); err != nil {
		return fmt.Errorf("pdf: validate %s: %w", path, err)
	}
	return nil
}
