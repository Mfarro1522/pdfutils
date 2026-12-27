package ext

import (
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/apperr"
	"pdfutils/internal/fakebin"
)

// The Windows installers do not touch PATH, so tools must be found in
// the folders they install to.
func TestLookupFindsStandardInstalls(t *testing.T) {
	for bin, rel := range map[string]string{
		Ghostscript: `gs\gs10.05.1\bin\gswin64c.exe`,
		LibreOffice: `LibreOffice\program\soffice.com`,
		Tesseract:   `Tesseract-OCR\tesseract.exe`,
		WordCraft:   `ArtCraft\WordCraft\wordcraft-cli.exe`,
		GridCraft:   `ArtCraft\GridCraft\gridcraft-cli.exe`,
		DeckCraft:   `ArtCraft\DeckCraft\deckcraft-cli.exe`,
	} {
		for env, sub := range map[string]string{"ProgramFiles": "", "LOCALAPPDATA": "Programs"} {
			t.Run(bin+" in "+env, func(t *testing.T) {
				fakebin.Isolate(t)
				if Detect(bin) {
					t.Fatal("must not be detected before installing it")
				}
				root := t.TempDir()
				t.Setenv(env, root)
				want := fakebin.InstallAt(t, filepath.Join(root, sub, rel), "fail")
				if got, err := lookup(bin); err != nil || got != want {
					t.Fatalf("lookup = %q (%v), want %q", got, err, want)
				}
			})
		}
	}
}

func TestLookupPicksTheNewestGhostscript(t *testing.T) {
	fakebin.Isolate(t)
	root := t.TempDir()
	t.Setenv("ProgramFiles", root)
	var want string
	for _, v := range []string{"gs9.56.1", "gs10.04.0", "gs10.05.1"} {
		want = fakebin.InstallAt(t, filepath.Join(root, "gs", v, "bin", "gswin64c.exe"), "fail")
	}
	if got, err := lookup(Ghostscript); err != nil || got != want {
		t.Fatalf("lookup = %q (%v), want %q", got, err, want)
	}
}

func TestLookupPrefersPath(t *testing.T) {
	fakebin.Isolate(t)
	root := t.TempDir()
	t.Setenv("ProgramFiles", root)
	fakebin.InstallAt(t, filepath.Join(root, `Tesseract-OCR\tesseract.exe`), "fail")
	want := filepath.Join(fakebin.Install(t, Tesseract, "fail"), "tesseract.exe")
	if got, err := lookup(Tesseract); err != nil || got != want {
		t.Fatalf("lookup = %q (%v), want %q", got, err, want)
	}
}

// Batch files run through cmd.exe, which would reinterpret user paths.
func TestLookupIgnoresBatchFiles(t *testing.T) {
	fakebin.Isolate(t)
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for _, name := range []string{"tesseract.bat", "tesseract.cmd"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("@exit /b 0\r\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if p, err := lookup(Tesseract); err == nil {
		t.Fatalf("lookup must ignore batch files, got %s", p)
	}
}

func TestOpenPathMissingFile(t *testing.T) {
	// Opening something that exists would pop up a real window.
	err := OpenPath(filepath.Join(t.TempDir(), "gone.pdf"))
	if apperr.CodeOf(err) != apperr.NotFound {
		t.Fatalf("err = %v, want not_found", err)
	}
}
