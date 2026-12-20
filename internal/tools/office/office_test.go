package office

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"pdfutils/internal/apperr"
	"pdfutils/internal/ext"
	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

// fakeSoffice installs a soffice stub that converts every absolute
// input path to <outdir>/<base>.pdf using a fixture PDF.
func fakeSoffice(t *testing.T, fixture string) {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "soffice")
	body := `#!/bin/sh
outdir=""
for a in "$@"; do
  if [ "$prev" = "--outdir" ]; then outdir="$a"; fi
  case "$a" in
    /*) if [ -f "$a" ]; then
          base=$(basename "$a"); base=${base%%.*}
          cp "$FIXTURE" "$outdir/$base.pdf"
        fi ;;
  esac
  prev="$a"
done
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	// Keep the system PATH so coreutils stay reachable; the stub wins
	// by being first.
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FIXTURE", fixture)
}

// fakeArtCraft installs a stub for an ArtCraft CLI that handles
// "convert <in> <out>" by copying the fixture to <out>. It shares PATH
// with any other stub already installed.
func fakeArtCraft(t *testing.T, bin, fixture string) {
	t.Helper()
	dir := t.TempDir()
	body := `#!/bin/sh
[ "$1" = convert ] && [ -f "$2" ] || exit 2
cp "$FIXTURE" "$3"
`
	if err := os.WriteFile(filepath.Join(dir, bin), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FIXTURE", fixture)
}

// failingBin installs a stub named bin that always fails.
func failingBin(t *testing.T, bin string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, bin), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func fixturePDF(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "fixture.pdf")
	if err := os.WriteFile(p, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// isolatePath leaves only the system tools on PATH, so no real
// LibreOffice or ArtCraft install leaks into a test.
func isolatePath(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, tool := range []string{"sh", "cp", "basename"} {
		p, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s not found", tool)
		}
		if err := os.Symlink(p, filepath.Join(dir, tool)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
}

func docFile(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte("fake document"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUnavailableWithoutConverters(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tool := New()
	if tool.Available() {
		t.Fatal("must be unavailable without soffice or ArtCraft")
	}
	if tool.Dependency() != "soffice / ArtCraft" {
		t.Fatalf("dependency = %q", tool.Dependency())
	}
}

func TestAvailableWithOnlyArtCraft(t *testing.T) {
	for _, bin := range []string{ext.WordCraft, ext.GridCraft, ext.DeckCraft} {
		t.Run(bin, func(t *testing.T) {
			isolatePath(t)
			fakeArtCraft(t, bin, "unused")
			if !New().Available() {
				t.Fatalf("must be available with %s", bin)
			}
		})
	}
}

func TestRunConvertsWithArtCraft(t *testing.T) {
	isolatePath(t)
	fixture := fixturePDF(t)
	fakeArtCraft(t, ext.WordCraft, fixture)
	fakeArtCraft(t, ext.GridCraft, fixture)
	fakeArtCraft(t, ext.DeckCraft, fixture)

	in := []string{docFile(t, "carta.DOCX"), docFile(t, "cuentas.xlsx"), docFile(t, "charla.pptx")}
	res, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "convertido"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := []string{"carta_convertido.pdf", "cuentas_convertido.pdf", "charla_convertido.pdf"}
	if len(res.Outputs) != len(want) {
		t.Fatalf("outputs = %v, want %v", res.Outputs, want)
	}
	for i, out := range res.Outputs {
		if filepath.Base(out) != want[i] {
			t.Fatalf("output %d = %s, want %s", i, filepath.Base(out), want[i])
		}
		if err := pdf.Validate(out); err != nil {
			t.Fatalf("validate %s: %v", out, err)
		}
	}
}

func TestRunPrefersArtCraftOverLibreOffice(t *testing.T) {
	isolatePath(t)
	failingBin(t, ext.LibreOffice)
	fakeArtCraft(t, ext.WordCraft, fixturePDF(t))

	in := []string{docFile(t, "carta.odt")}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "x"}); err != nil {
		t.Fatalf("Run must use wordcraft-cli, not soffice: %v", err)
	}
}

func TestRunFallsBackToLibreOffice(t *testing.T) {
	isolatePath(t)
	fixture := fixturePDF(t)
	fakeSoffice(t, fixture)
	// DeckCraft does not read .odp, and GridCraft is not installed.
	failingBin(t, ext.DeckCraft)

	in := []string{docFile(t, "charla.odp"), docFile(t, "cuentas.xlsx")}
	res, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "x"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Outputs) != 2 {
		t.Fatalf("outputs = %v, want 2", res.Outputs)
	}
}

func TestRunRejectsFormatWithoutConverter(t *testing.T) {
	isolatePath(t)
	fakeArtCraft(t, ext.WordCraft, fixturePDF(t))

	good := docFile(t, "carta.docx")
	in := []string{good, docFile(t, "charla.odp")}
	_, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "x"})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != apperr.DependencyMissing {
		t.Fatalf("err = %v, want dependency_missing", err)
	}
	// Nothing is converted when one input cannot be.
	if _, err := os.Stat(filepath.Join(filepath.Dir(good), "carta_x.pdf")); !os.IsNotExist(err) {
		t.Fatalf("no output must be written, stat err = %v", err)
	}
}

func TestRunConvertsDocuments(t *testing.T) {
	isolatePath(t)
	fakeSoffice(t, fixturePDF(t))

	in := []string{docFile(t, "carta.docx"), docFile(t, "notas.odt")}
	res, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "convertido"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(res.Outputs) != 2 {
		t.Fatalf("outputs = %v, want 2", res.Outputs)
	}
	if base := filepath.Base(res.Outputs[0]); base != "carta_convertido.pdf" {
		t.Fatalf("got %s, want carta_convertido.pdf", base)
	}
	if err := pdf.Validate(res.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestRunFailsWhenNothingProduced(t *testing.T) {
	// A soffice stub that converts nothing.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "soffice"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	in := []string{docFile(t, "carta.docx")}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "x"}); err == nil {
		t.Fatal("missing conversion must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil, Suffix: "x"}); err == nil {
		t.Fatal("no inputs must fail")
	}
}
