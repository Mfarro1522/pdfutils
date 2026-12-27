//go:build !windows

package ext

import (
	"strings"
	"testing"

	"pdfutils/internal/apperr"
	"pdfutils/internal/fakebin"
)

func TestOpenPathWithoutDesktopHandler(t *testing.T) {
	dir := t.TempDir()
	fakebin.Isolate(t)
	err := OpenPath(dir)
	if apperr.CodeOf(err) != apperr.DependencyMissing || !strings.Contains(err.Error(), xdgOpen) {
		t.Fatalf("err = %v, want a missing xdg-open", err)
	}
}

func TestOpenPathRunsTheDesktopHandler(t *testing.T) {
	dir := t.TempDir()
	fakebin.Isolate(t)
	fakebin.Install(t, xdgOpen, "fail")
	if err := OpenPath(dir); err != nil {
		t.Fatalf("OpenPath: %v", err)
	}
}
