package office

import (
	"context"
	"os"
	"path/filepath"
	"testing"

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

func docFile(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte("fake document"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUnavailableWithoutLibreOffice(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tool := New()
	if tool.Available() {
		t.Fatal("must be unavailable without soffice")
	}
	if tool.Dependency() != ext.LibreOffice {
		t.Fatalf("dependency = %q", tool.Dependency())
	}
}

func TestRunConvertsDocuments(t *testing.T) {
	fixture := filepath.Join(t.TempDir(), "fixture.pdf")
	if err := os.WriteFile(fixture, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeSoffice(t, fixture)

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
