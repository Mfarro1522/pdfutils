// Package ext detects and invokes the optional external binaries
// (Ghostscript, LibreOffice, the ArtCraft CLIs, Tesseract, xdg-open). The core never
// depends on them: when a binary is missing its tools show up as
// unavailable in the UI. Everything runs with explicit arguments,
// never through a shell.
package ext

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"pdfutils/internal/apperr"
)

// Binary names of the optional external tools.
const (
	Ghostscript = "gs"
	LibreOffice = "soffice"
	Tesseract   = "tesseract"
	XDGOpen     = "xdg-open"

	// ArtCraft (getartcraft.com) command-line converters, one per app.
	WordCraft = "wordcraft-cli"
	GridCraft = "gridcraft-cli"
	DeckCraft = "deckcraft-cli"
)

// Per-invocation timeouts for optional external binaries.
const (
	GhostscriptTimeout = 10 * time.Minute
	LibreOfficeTimeout = 5 * time.Minute
	ArtCraftTimeout    = 5 * time.Minute
	TesseractTimeout   = 5 * time.Minute
)

// Availability reports which optional binaries were found on PATH.
type Availability struct {
	Ghostscript bool `json:"ghostscript"`
	LibreOffice bool `json:"libreOffice"`
	Tesseract   bool `json:"tesseract"`
}

// Detect reports whether bin is reachable on PATH.
func Detect(bin string) bool {
	_, err := exec.LookPath(bin)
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
// child process group is killed and the error carries apperr.Cancelled
// or apperr.Timeout.
func Invoke(ctx context.Context, bin string, args ...string) (string, error) {
	if !Detect(bin) {
		return "", apperr.Wrap(apperr.DependencyMissing, fmt.Errorf("ext: %s not found", bin))
	}
	if err := ctx.Err(); err != nil {
		return "", apperr.FromContext(fmt.Errorf("ext: %s: %w", bin, err))
	}

	var out bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdout = &out
	cmd.Stderr = &out
	// Put the child in its own process group so cancelling kills any
	// helper processes it spawned (e.g. soffice.bin or shell wrappers).
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
			return err
		}
		return os.ErrProcessDone
	}
	cmd.WaitDelay = 500 * time.Millisecond

	if err := cmd.Run(); err != nil {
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

// OpenPath opens a file or directory with the desktop handler. It does
// not wait for the viewer to close.
func OpenPath(path string) error {
	if !Detect(XDGOpen) {
		return apperr.Wrap(apperr.DependencyMissing, fmt.Errorf("ext: %s not found", XDGOpen))
	}
	cmd := exec.Command(XDGOpen, path)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ext: open %s: %w", path, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
