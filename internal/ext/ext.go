// Package ext detects and invokes the optional external binaries
// (Ghostscript, LibreOffice, the ArtCraft CLIs, Tesseract). The core never
// depends on them: when a binary is missing its tools show up as
// unavailable in the UI. Everything runs with explicit arguments,
// never through a shell.
//
// What differs between systems lives in ext_unix.go and ext_windows.go:
// lookup (where a binary is), runTree (run it and kill its whole process
// tree on cancel) and openPath.
package ext

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"pdfutils/internal/apperr"
)

// Names of the optional external tools. lookup maps them to the actual
// executable, which on Windows can be called differently.
const (
	Ghostscript = "gs"
	LibreOffice = "soffice"
	Tesseract   = "tesseract"

	// ArtCraft (getartcraft.com) command-line converters, one per app.
	WordCraft = "wordcraft-cli"
	GridCraft = "gridcraft-cli"
	DeckCraft = "deckcraft-cli"
)

// killWait bounds how long Invoke waits for the output pipes of a
// cancelled process to close.
const killWait = 500 * time.Millisecond

// Per-invocation timeouts for optional external binaries.
const (
	GhostscriptTimeout = 10 * time.Minute
	LibreOfficeTimeout = 5 * time.Minute
	ArtCraftTimeout    = 5 * time.Minute
	TesseractTimeout   = 5 * time.Minute
)

// Availability reports which optional binaries are installed.
type Availability struct {
	Ghostscript bool `json:"ghostscript"`
	LibreOffice bool `json:"libreOffice"`
	Tesseract   bool `json:"tesseract"`
}

// Detect reports whether bin is installed.
func Detect(bin string) bool {
	_, err := lookup(bin)
	return err == nil
}

// DetectAll checks every optional binary on each query.
func DetectAll() Availability {
	return Availability{
		Ghostscript: Detect(Ghostscript),
		LibreOffice: Detect(LibreOffice),
		Tesseract:   Detect(Tesseract),
	}
}

// Invoke runs bin with explicit arguments under ctx and returns its
// combined output. On cancellation or deadline expiration, the entire
// child process tree is killed and the error carries apperr.Cancelled
// or apperr.Timeout.
func Invoke(ctx context.Context, bin string, args ...string) (string, error) {
	path, err := lookup(bin)
	if err != nil {
		return "", apperr.Wrap(apperr.DependencyMissing, fmt.Errorf("ext: %s not found", bin))
	}
	if err := ctx.Err(); err != nil {
		return "", apperr.FromContext(fmt.Errorf("ext: %s: %w", bin, err))
	}

	var out bytes.Buffer
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Stdout = &out
	cmd.Stderr = &out
	cmd.WaitDelay = killWait

	if err := runTree(cmd); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return out.String(), apperr.FromContext(fmt.Errorf("ext: %s: %w", bin, ctxErr))
		}
		return out.String(), apperr.Wrap(apperr.ExternalFailed, fmt.Errorf("ext: %s: %w: %s", bin, err, out.String()))
	}
	return out.String(), nil
}

// TesseractLangs lists the language packs Tesseract can use. It leaves
// out the "osd" and "equ" helper models, which are not text languages.
// A missing binary yields an empty list, not an error: the OCR tool is
// already shown as unavailable in that case.
func TesseractLangs() ([]string, error) {
	if !Detect(Tesseract) {
		return []string{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), TesseractTimeout)
	defer cancel()
	out, err := Invoke(ctx, Tesseract, "--list-langs")
	if err != nil {
		return nil, err
	}
	langs := []string{}
	for _, field := range strings.Split(out, "\n") {
		lang := strings.TrimSpace(field)
		// The header line ("List of available languages…") has spaces.
		if lang == "" || strings.Contains(lang, " ") || lang == "osd" || lang == "equ" {
			continue
		}
		langs = append(langs, lang)
	}
	return langs, nil
}

// OpenPath opens a file or directory with the desktop's default
// application. It does not wait for the viewer to close.
func OpenPath(path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("ext: open: %w", err)
	}
	return openPath(path)
}
