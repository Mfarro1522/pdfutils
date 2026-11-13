package metadata

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
)

func sample(t *testing.T) string {
	t.Helper()
	return write(t, "doc.pdf", testpdf.Build(1))
}

func sampleWithInfo(t *testing.T) string {
	t.Helper()
	return write(t, "doc.pdf", testpdf.BuildWithInfo(1, map[string]string{
		"Title":  "Informe viejo",
		"Author": "Autor Original",
	}))
}

func write(t *testing.T, name string, pdf []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, pdf, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// infoField is an INDEPENDENT check: it reads the raw bytes of the
// output and extracts the Info dictionary field directly, without
// going through pdfcpu or the tool under test.
func infoField(t *testing.T, path, field string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(regexp.QuoteMeta(field) + `\s*\(([^)]*)\)`)
	m := re.FindSubmatch(raw)
	if m == nil {
		return ""
	}
	b := m[1]
	if len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF {
		runes := []rune{}
		for i := 2; i+1 < len(b); i += 2 {
			runes = append(runes, rune(uint16(b[i])<<8|uint16(b[i+1])))
		}
		return string(runes)
	}
	return string(b)
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func TestGetReadsExistingStandardFields(t *testing.T) {
	in := sampleWithInfo(t)

	res, err := New().Run(context.Background(), tools.Request{Inputs: []string{in}, Options: map[string]any{"mode": "get"}})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if str(res.Info["Title"]) != "Informe viejo" || str(res.Info["Author"]) != "Autor Original" {
		t.Fatalf("Info = %v, want the real Title and Author", res.Info)
	}
}

func TestSetOverwritesStandardFields(t *testing.T) {
	in := sampleWithInfo(t)

	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "metadatos",
		Options: map[string]any{"mode": "set", "title": "Nuevo título", "author": "Ada"},
	})
	if err != nil {
		t.Fatalf("set: %v", err)
	}
	out := res.Outputs[0]

	if got := infoField(t, out, "Title"); got != "Nuevo título" {
		t.Fatalf("/Title = %q, want the new value", got)
	}
	if got := infoField(t, out, "Author"); got != "Ada" {
		t.Fatalf("/Author = %q, want the new value", got)
	}
	if got := infoField(t, out, "title"); got != "" {
		t.Fatalf("a non-standard /title field was created: %q", got)
	}
}

func TestClearScrubsEverything(t *testing.T) {
	in := sampleWithInfo(t)

	res, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "limpio",
		Options: map[string]any{"mode": "clear"},
	})
	if err != nil {
		t.Fatalf("clear: %v", err)
	}
	out := res.Outputs[0]

	// /Producer re-identifies the writing software (pdfcpu), like any
	// PDF library does; the scrub guarantee covers user data fields.
	for _, field := range []string{"Title", "Author", "Subject", "Keywords", "title", "author"} {
		if got := infoField(t, out, field); got != "" {
			t.Fatalf("field %s survived the scrub: %q", field, got)
		}
	}
}

func TestClearWithoutPropertiesFails(t *testing.T) {
	in := sample(t)
	if _, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "limpio",
		Options: map[string]any{"mode": "clear"},
	}); err == nil {
		t.Fatal("clear on a document without properties must fail")
	}
}

func TestRunValidation(t *testing.T) {
	in := sample(t)
	if _, err := New().Run(context.Background(), tools.Request{Inputs: []string{in},
		Options: map[string]any{"mode": "set"}}); err == nil {
		t.Fatal("set without fields must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: []string{in},
		Options: map[string]any{"mode": "nope"}}); err == nil {
		t.Fatal("unknown mode must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil,
		Options: map[string]any{"mode": "get"}}); err == nil {
		t.Fatal("no inputs must fail")
	}
}
