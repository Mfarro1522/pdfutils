// Package ext detects the optional external binaries (Ghostscript,
// LibreOffice, Tesseract). The core never depends on them: when a
// binary is missing its tools show up as unavailable in the UI.
package ext

import "os/exec"

// Binary names of the optional external tools.
const (
	Ghostscript = "gs"
	LibreOffice = "soffice"
	Tesseract   = "tesseract"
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
