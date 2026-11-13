package protect

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"pdfutils/internal/pdf"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
	"pdfutils/internal/tools/unlock"
)

func sample(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(p, testpdf.Build(2), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestProtectUnlockRoundTrip(t *testing.T) {
	in := sample(t)

	protected, err := New().Run(context.Background(), tools.Request{
		Inputs:  []string{in},
		Suffix:  "protegido",
		Options: map[string]any{"userPw": "s3cret", "ownerPw": "owner"},
	})
	if err != nil {
		t.Fatalf("protect: %v", err)
	}
	if fi, err := os.Stat(protected.Outputs[0]); err != nil || fi.Size() == 0 {
		t.Fatalf("protected file missing: %v", err)
	}

	// Without the password the document must refuse to open.
	if _, err := pdf.PageCount(protected.Outputs[0]); err == nil {
		t.Fatal("encrypted PDF must not be readable without a password")
	}

	opened, err := unlock.New().Run(context.Background(), tools.Request{
		Inputs:  protected.Outputs,
		Suffix:  "desbloqueado",
		Options: map[string]any{"password": "s3cret"},
	})
	if err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if n, err := pdf.PageCount(opened.Outputs[0]); err != nil || n != 2 {
		t.Fatalf("unlocked pages = %d (%v), want 2", n, err)
	}
	if err := pdf.Validate(opened.Outputs[0]); err != nil {
		t.Fatalf("validate: %v", err)
	}
}

func TestRunValidation(t *testing.T) {
	in := sample(t)
	if _, err := New().Run(context.Background(), tools.Request{Inputs: []string{in}, Suffix: "x"}); err == nil {
		t.Fatal("missing passwords must fail")
	}
	if _, err := New().Run(context.Background(), tools.Request{Inputs: nil, Suffix: "x",
		Options: map[string]any{"userPw": "a"}}); err == nil {
		t.Fatal("no inputs must fail")
	}
}
