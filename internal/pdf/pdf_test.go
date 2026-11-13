package pdf

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"

	"pdfutils/internal/testpdf"
)

var samplePDF = filepath.Join("..", "..", "testdata", "sample.pdf")

func TestPageCount(t *testing.T) {
	got, err := PageCount(samplePDF)
	if err != nil {
		t.Fatalf("PageCount: %v", err)
	}
	if got != 3 {
		t.Fatalf("got %d pages, want 3", got)
	}
}

func TestPageCountMissingFile(t *testing.T) {
	_, err := PageCount(filepath.Join(t.TempDir(), "nope.pdf"))
	if err == nil || !strings.HasPrefix(err.Error(), "pdf: open") {
		t.Fatalf("want open error, got %v", err)
	}
}

// PageCount must work with an unusable global config dir: it passes an
// explicit configuration instead of letting pdfcpu load its own.
func TestPageCountWithBrokenConfigHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "missing-dir"))
	n, err := PageCount(samplePDF)
	if err != nil || n != 3 {
		t.Fatalf("PageCount = %d (%v), want 3", n, err)
	}
}

func TestPageCountInvalidFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.pdf")
	if err := os.WriteFile(p, []byte("this is not a pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := PageCount(p); err == nil {
		t.Fatal("invalid file must fail")
	}
}

func TestValidate(t *testing.T) {
	if err := Validate(samplePDF); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestValidateInvalidFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.pdf")
	if err := os.WriteFile(p, []byte("still not a pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := Validate(p)
	if err == nil || !strings.HasPrefix(err.Error(), "pdf: validate") {
		t.Fatalf("want validate error, got %v", err)
	}
}

// The engine must never touch the user's pdfcpu config: it writes there
// and panics when it cannot (read-only or corrupt config dir).
func TestEngineConfigIsIsolated(t *testing.T) {
	conf := newConfig()
	if !conf.Offline {
		t.Fatal("engine configuration must set Offline")
	}
	if conf.Path != "" {
		t.Fatalf("engine configuration must be stateless, got path %q", conf.Path)
	}
}

func TestRecoverPanicConvertsToError(t *testing.T) {
	var err error
	func() {
		defer recoverPanic("test", &err)
		panic("boom")
	}()
	if err == nil || !strings.Contains(err.Error(), "engine panic: boom") {
		t.Fatalf("want panic converted to error, got %v", err)
	}
}

func TestRecoverPanicKeepsNormalError(t *testing.T) {
	var err error
	func() {
		defer recoverPanic("test", &err)
		err = os.ErrInvalid
	}()
	if err != os.ErrInvalid {
		t.Fatalf("non-panic error must pass through, got %v", err)
	}
}

func encodeUTF16BE(s string) []byte {
	u16 := utf16.Encode([]rune(s))
	out := make([]byte, 2, 2+2*len(u16))
	out[0], out[1] = 0xFE, 0xFF
	for _, c := range u16 {
		out = append(out, byte(c>>8), byte(c))
	}
	return out
}

func TestReviewInfoDictDecoding(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
		want string
	}{
		{
			name: "utf16be-surrogate-pair",
			raw:  encodeUTF16BE("Año café 😀"),
			want: "Año café 😀",
		},
		{
			name: "utf8-bom",
			raw:  append([]byte{0xEF, 0xBB, 0xBF}, []byte("Año café 😀")...),
			want: "Año café 😀",
		},
		{
			name: "pdfdocencoding-latin-and-quotes",
			// 0xE9 = é, 0xF1 = ñ, 0x8D = “, 0x8E = ”, 0xA0 = €
			raw:  []byte{0x8D, 'c', 'a', 'f', 0xE9, ' ', 'a', 0xF1, 'o', 0x8E, ' ', 0xA0},
			want: "“café año” €",
		},
		{
			name: "invalid-utf8-with-bom-stays-valid",
			raw:  []byte{0xEF, 0xBB, 0xBF, 'o', 'k', 0xFF, 0xFE},
			want: "ok\uFFFD",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := decodeTextBytes(tc.raw)
			if !utf8.ValidString(got) {
				t.Fatalf("decoded string is not valid UTF-8: %q", got)
			}
			if got != tc.want {
				t.Fatalf("decodeTextBytes = %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("roundtrip-setproperties-infodict", func(t *testing.T) {
		dir := t.TempDir()
		in := filepath.Join(dir, "in.pdf")
		out := filepath.Join(dir, "out.pdf")
		if err := os.WriteFile(in, testpdf.Build(1), 0o644); err != nil {
			t.Fatal(err)
		}
		const want = "Año café 😀"
		ctx := context.Background()
		if err := SetProperties(ctx, in, out, map[string]string{"title": want}); err != nil {
			t.Fatalf("SetProperties: %v", err)
		}
		props, err := InfoDict(ctx, out)
		if err != nil {
			t.Fatalf("InfoDict: %v", err)
		}
		if props["Title"] != want {
			t.Fatalf("Title = %q, want %q", props["Title"], want)
		}
	})
}
