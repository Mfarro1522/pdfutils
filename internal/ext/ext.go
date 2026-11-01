// Package ext detects and invokes the optional external binaries
// (Ghostscript, LibreOffice, Tesseract, xdg-open). The core never
// depends on them: when a binary is missing its tools show up as
// unavailable in the UI. Everything runs with explicit arguments,
// never through a shell.
package ext

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Binary names of the optional external tools.
const (
	Ghostscript = "gs"
	LibreOffice = "soffice"
	Tesseract   = "tesseract"
	XDGOpen     = "xdg-open"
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

// DetectAll checks every optional binary; called once at startup.
func DetectAll() Availability {
	return Availability{
		Ghostscript: Detect(Ghostscript),
		LibreOffice: Detect(LibreOffice),
		Tesseract:   Detect(Tesseract),
	}
}

// Invoke runs bin with explicit arguments and returns its combined
// output. The error carries the output to explain what went wrong.
func Invoke(bin string, args ...string) (string, error) {
	if !Detect(bin) {
		return "", fmt.Errorf("ext: %s not found", bin)
	}
	var out bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("ext: %s: %w: %s", bin, err, out.String())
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
	out, err := Invoke(Tesseract, "--list-langs")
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
		return fmt.Errorf("ext: %s not found", XDGOpen)
	}
	cmd := exec.Command(XDGOpen, path)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ext: open %s: %w", path, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
