package office

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pdfutils/internal/apperr"
	"pdfutils/internal/ext"
	"pdfutils/internal/fakebin"
	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

func TestMain(m *testing.M) {
	os.Exit(fakebin.Main(m, fakebin.Handlers{
		// "soffice … --outdir <dir> <in>" writes <dir>/<base>.pdf.
		"soffice": func(args []string) int {
			i := slices.Index(args, "--outdir")
			if i < 0 || i+2 >= len(args) {
				return 2
			}
			in := args[i+2]
			if _, err := os.Stat(in); err != nil {
				return 2
			}
			base := strings.TrimSuffix(filepath.Base(in), filepath.Ext(in))
			return fakebin.CopyFile(os.Getenv("FIXTURE"), filepath.Join(args[i+1], base+".pdf"))
		},
		// "<app>-cli convert <in> <out>" writes <out>.
		"artcraft": func(args []string) int {
			if len(args) != 3 || args[0] != "convert" {
				return 2
			}
			if _, err := os.Stat(args[1]); err != nil {
				return 2
			}
			return fakebin.CopyFile(os.Getenv("FIXTURE"), args[2])
		},
		"fail":    func([]string) int { return 1 },
		"nothing": func([]string) int { return 0 },
	}))
}

func fakeSoffice(t *testing.T, fixture string) {
	t.Helper()
	fakebin.Install(t, ext.LibreOffice, "soffice")
	t.Setenv("FIXTURE", fixture)
}

func fakeArtCraft(t *testing.T, bin, fixture string) {
	t.Helper()
	fakebin.Install(t, bin, "artcraft")
	t.Setenv("FIXTURE", fixture)
}

func fixturePDF(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "fixture.pdf")
	if err := os.WriteFile(p, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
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
	fakebin.Isolate(t)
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
			fakebin.Isolate(t)
			fakeArtCraft(t, bin, "unused")
			if !New().Available() {
				t.Fatalf("must be available with %s", bin)
			}
		})
	}
}

func TestRunConvertsWithArtCraft(t *testing.T) {
	fakebin.Isolate(t)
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
	fakebin.Isolate(t)
	fakebin.Install(t, ext.LibreOffice, "fail")
	fakeArtCraft(t, ext.WordCraft, fixturePDF(t))

	in := []string{docFile(t, "carta.odt")}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "x"}); err != nil {
		t.Fatalf("Run must use wordcraft-cli, not soffice: %v", err)
	}
}

func TestRunFallsBackToLibreOffice(t *testing.T) {
	fakebin.Isolate(t)
	fixture := fixturePDF(t)
	fakeSoffice(t, fixture)
	// DeckCraft does not read .odp, and GridCraft is not installed.
	fakebin.Install(t, ext.DeckCraft, "fail")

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
	fakebin.Isolate(t)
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
	fakebin.Isolate(t)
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
	fakebin.Isolate(t)
	fakebin.Install(t, ext.LibreOffice, "nothing")

	in := []string{docFile(t, "carta.docx")}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: in, Suffix: "x"}); err == nil {
		t.Fatal("missing conversion must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil, Suffix: "x"}); err == nil {
		t.Fatal("no inputs must fail")
	}
}
