package unlock

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
	"pdfutils/internal/tools/protect"
)

func TestWrongPasswordFails(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "doc.pdf")
	if err := os.WriteFile(in, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}

	protected, err := protect.New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "protegido",
		Options: map[string]any{"userPw": "right"},
	})
	if err != nil {
		t.Fatalf("protect: %v", err)
	}

	if _, err := New().Run(context.Background(), tools.Request{
		Inputs:  protected.Outputs,
		Suffix:  "x",
		Options: map[string]any{"password": "wrong"},
	}); err == nil {
		t.Fatal("wrong password must fail")
	}

	if _, err := New().Run(context.Background(), tools.Request{
		Inputs: []string{in}, Suffix: "x", Options: map[string]any{"password": ""},
	}); err == nil {
		t.Fatal("empty password must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil, Suffix: "x",
		Options: map[string]any{"password": "a"}}); err == nil {
		t.Fatal("no inputs must fail")
	}
}
