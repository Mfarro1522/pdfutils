package app

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pdfutils/internal/ext"
	"pdfutils/internal/fakebin"
	"pdfutils/internal/testpdf"
	"pdfutils/internal/tools"
	"pdfutils/internal/tools/pdfoffice"
)

func TestMain(m *testing.M) {
	os.Exit(fakebin.Main(m, fakebin.Handlers{
		// Signals that it started and never finishes on its own.
		"hang": func([]string) int {
			if err := os.WriteFile(os.Getenv("READY"), nil, 0o644); err != nil {
				return 1
			}
			time.Sleep(30 * time.Second)
			return 0
		},
	}))
}

func newTestApp(t *testing.T) *App {
	t.Helper()
	a, err := New()
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a
}

func TestToolsRegistryComplete(t *testing.T) {
	a := newTestApp(t)
	got := a.Tools()

	wantIDs := []string{
		"merge", "split", "compress", "rotate", "organize", "images",
		"watermark", "pagenumbers", "protect", "unlock", "extract",
		"metadata", "office", "pdfoffice", "ocr",
	}
	if len(got) != len(wantIDs) {
		t.Fatalf("Tools() returned %d entries, want %d", len(got), len(wantIDs))
	}
	for i, id := range wantIDs {
		if got[i].ID != id {
			t.Fatalf("Tools()[%d] = %q, want %q", i, got[i].ID, id)
		}
	}
	for _, info := range got {
		if info.ID == "office" {
			if info.Available != officeDetected() {
				t.Fatal("office availability must follow soffice or ArtCraft detection")
			}
		}
		if info.ID == "ocr" {
			if info.Available != ext.Detect(ext.Tesseract) {
				t.Fatal("ocr availability must follow tesseract detection")
			}
		}
	}
}

func TestRunValidation(t *testing.T) {
	a := newTestApp(t)

	if _, err := a.Run("", tools.Request{Inputs: []string{"a.pdf"}, Suffix: "x"}); err == nil {
		t.Error("empty tool ID must fail")
	}
	if _, err := a.Run("merge", tools.Request{}); err == nil {
		t.Error("empty inputs must fail")
	}
	if _, err := a.Run("merge", tools.Request{Inputs: []string{"a.pdf"}}); err == nil {
		t.Error("missing suffix must fail")
	}
	if _, err := a.Run("nope", tools.Request{Inputs: []string{"a.pdf"}, Suffix: "x"}); err == nil {
		t.Error("unknown tool must fail")
	}
}

func TestSaveImage(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "doc.pdf")
	if err := os.WriteFile(in, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}

	a := newTestApp(t)
	first, err := a.SaveImage(in, "imagenes", "png", 1, []byte("png-bytes-1"))
	if err != nil {
		t.Fatalf("SaveImage: %v", err)
	}
	second, err := a.SaveImage(in, "imagenes", "png", 2, []byte("png-bytes-2"))
	if err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	if base := filepath.Base(first.Outputs[0]); base != "doc_imagenes_1.png" {
		t.Fatalf("got %s, want doc_imagenes_1.png", base)
	}
	data, err := os.ReadFile(second.Outputs[0])
	if err != nil || string(data) != "png-bytes-2" {
		t.Fatalf("image content = %q (%v)", data, err)
	}

	if _, err := a.SaveImage(in, "imagenes", "jpg", 3, []byte("j")); err != nil {
		t.Fatalf("jpg: %v", err)
	} else if base := filepath.Base(first.Outputs[0]); filepath.Ext(base) != ".png" {
		t.Fatal("png extension expected for the first call")
	}
}

func TestSaveImageValidation(t *testing.T) {
	a := newTestApp(t)
	if _, err := a.SaveImage("", "x", "png", 1, []byte("a")); err == nil {
		t.Error("missing input must fail")
	}
	if _, err := a.SaveImage("a.pdf", "x", "png", 1, nil); err == nil {
		t.Error("missing data must fail")
	}
	if _, err := a.SaveImage("a.pdf", "x", "png", 0, []byte("a")); err == nil {
		t.Error("zero index must fail")
	}
}

func TestCancelImagesDiscard(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "doc.pdf")
	if err := os.WriteFile(in, testpdf.Build(2), 0o644); err != nil {
		t.Fatal(err)
	}

	a := newTestApp(t)
	first, err := a.SaveImage(in, "imagenes", "png", 1, []byte("png-bytes-1"))
	if err != nil {
		t.Fatalf("SaveImage 1: %v", err)
	}
	second, err := a.SaveImage(in, "imagenes", "png", 2, []byte("png-bytes-2"))
	if err != nil {
		t.Fatalf("SaveImage 2: %v", err)
	}

	if _, err := os.Stat(first.Outputs[0]); err != nil {
		t.Fatalf("first image does not exist on disk: %v", err)
	}
	if _, err := os.Stat(second.Outputs[0]); err != nil {
		t.Fatalf("second image does not exist on disk: %v", err)
	}

	thirdPath := filepath.Join(dir, "manual.png")
	manualContent := []byte("user-file-bytes-must-remain")
	if err := os.WriteFile(thirdPath, manualContent, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := a.DiscardImages([]string{first.Outputs[0], second.Outputs[0], thirdPath}); err != nil {
		t.Fatalf("DiscardImages: %v", err)
	}

	if _, err := os.Stat(first.Outputs[0]); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected first image to be deleted, got err: %v", err)
	}
	if _, err := os.Stat(second.Outputs[0]); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected second image to be deleted, got err: %v", err)
	}

	thirdRead, err := os.ReadFile(thirdPath)
	if err != nil {
		t.Fatalf("manual file missing after DiscardImages: %v", err)
	}
	if string(thirdRead) != string(manualContent) {
		t.Fatalf("manual file content modified: got %q, want %q", thirdRead, manualContent)
	}

	// Recreate a file at first.Outputs[0] and verify calling DiscardImages again does NOT delete it
	recreatedContent := []byte("recreated-after-discard")
	if err := os.WriteFile(first.Outputs[0], recreatedContent, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.DiscardImages([]string{first.Outputs[0]}); err != nil {
		t.Fatalf("DiscardImages on forgotten path: %v", err)
	}
	recreatedRead, err := os.ReadFile(first.Outputs[0])
	if err != nil {
		t.Fatalf("recreated file should not have been deleted: %v", err)
	}
	if string(recreatedRead) != string(recreatedContent) {
		t.Fatalf("recreated file content modified: got %q, want %q", recreatedRead, recreatedContent)
	}
}

func TestExternals(t *testing.T) {
	got := newTestApp(t).Externals()
	if got.Ghostscript != ext.Detect(ext.Ghostscript) {
		t.Fatal("ghostscript detection mismatch")
	}
	if got.Tesseract != ext.Detect(ext.Tesseract) {
		t.Fatal("tesseract detection mismatch")
	}
}

func TestOpenMissingFileReportsNotFound(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "sub", "gone.pdf")
	a := newTestApp(t)
	for name, open := range map[string]func(string) error{"file": a.OpenFile, "folder": a.OpenFolder} {
		if err := open(missing); err == nil || !strings.HasPrefix(err.Error(), "E:not_found|") {
			t.Fatalf("%s: err = %v, want not_found", name, err)
		}
	}
}

func TestPageJobBindings(t *testing.T) {
	a := newTestApp(t)
	t.Cleanup(func() { a.Shutdown(context.Background()) })

	input := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(input, testpdf.Build(1), 0o600); err != nil {
		t.Fatal(err)
	}
	job, err := a.BeginJob()
	if err != nil {
		t.Fatal(err)
	}
	page := pdfoffice.Page{Width: 612, Height: 792, Runs: []pdfoffice.Run{{Text: "hola", X: 72, Y: 100, Width: 20, Size: 12}}}
	if err := a.ConvertPage(job, 1, page); err != nil {
		t.Fatal(err)
	}
	res, err := a.Run("pdfoffice", tools.Request{
		Inputs:  []string{input},
		Suffix:  "convertido",
		Options: map[string]any{"job": job, "format": "docx"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Outputs) != 1 || filepath.Ext(res.Outputs[0]) != ".docx" {
		t.Errorf("outputs = %v", res.Outputs)
	}

	other, err := a.BeginJob()
	if err != nil {
		t.Fatal(err)
	}
	a.AbortJob(other)
	if err := a.ConvertPage(other, 1, page); err == nil {
		t.Error("an aborted job took a page")
	}
	if err := a.OCRPage("nope", 1, 150, "spa", []byte("x")); err == nil {
		t.Error("OCR on an unknown job")
	}
}

func TestOCRLanguagesBinding(t *testing.T) {
	if _, err := newTestApp(t).OCRLanguages(); err != nil {
		t.Errorf("OCRLanguages: %v", err)
	}
}

func TestReviewErrorCodes(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()

	twoPages := filepath.Join(dir, "two.pdf")
	if err := os.WriteFile(twoPages, testpdf.Build(2), 0o644); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(dir, "plain.pdf")
	if err := os.WriteFile(plain, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}
	garbage := filepath.Join(dir, "garbage.pdf")
	if err := os.WriteFile(garbage, []byte("not a valid pdf"), 0o644); err != nil {
		t.Fatal(err)
	}

	protRes, err := a.Run("protect", tools.Request{
		Inputs:  []string{plain},
		Suffix:  "locked",
		Options: map[string]any{"userPw": "secret"},
	})
	if err != nil {
		t.Fatalf("protect: %v", err)
	}
	protected := protRes.Outputs[0]

	cases := []struct {
		name   string
		toolID string
		req    tools.Request
		prefix string
	}{
		{
			name:   "encrypted-pdf-in-merge",
			toolID: "merge",
			req:    tools.Request{Inputs: []string{protected, plain}, Suffix: "m"},
			prefix: "E:encrypted|",
		},
		{
			name:   "wrong-password-in-unlock",
			toolID: "unlock",
			req: tools.Request{
				Inputs:  []string{protected},
				Suffix:  "u",
				Options: map[string]any{"password": "wrong"},
			},
			prefix: "E:wrong_password|",
		},
		{
			name:   "missing-file",
			toolID: "compress",
			req:    tools.Request{Inputs: []string{filepath.Join(dir, "missing.pdf")}, Suffix: "c"},
			prefix: "E:not_found|",
		},
		{
			name:   "out-of-range-extract",
			toolID: "extract",
			req: tools.Request{
				Inputs:  []string{twoPages},
				Suffix:  "e",
				Options: map[string]any{"pages": "99"},
			},
			prefix: "E:invalid_selection|",
		},
		{
			name:   "garbage-pdf",
			toolID: "rotate",
			req: tools.Request{
				Inputs:  []string{garbage},
				Suffix:  "r",
				Options: map[string]any{"angle": float64(90)},
			},
			prefix: "E:invalid_pdf|",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := a.Run(tc.toolID, tc.req)
			if err == nil {
				t.Fatalf("expected error with prefix %q, got nil", tc.prefix)
			}
			if !strings.HasPrefix(err.Error(), tc.prefix) {
				t.Fatalf("got %q, want prefix %q", err.Error(), tc.prefix)
			}
		})
	}
}

func TestReviewCancelLeavesNoOutput(t *testing.T) {
	readyFile := filepath.Join(t.TempDir(), "gs.started")
	fakebin.Install(t, ext.Ghostscript, "hang")
	t.Setenv("READY", readyFile)

	inDir := t.TempDir()
	inFile := filepath.Join(inDir, "doc.pdf")
	if err := os.WriteFile(inFile, testpdf.Build(1), 0o644); err != nil {
		t.Fatal(err)
	}

	a := newTestApp(t)
	errCh := make(chan error, 1)
	go func() {
		_, err := a.Run("compress", tools.Request{
			Inputs:  []string{inFile},
			Suffix:  "c",
			Options: map[string]any{"engine": "gs", "level": "ebook"},
		})
		errCh <- err
	}()

	deadline := time.Now().Add(20 * time.Second)
	for {
		if _, err := os.Stat(readyFile); err == nil {
			break
		}
		if time.Now().After(deadline) {
			a.Cancel()
			t.Fatal("gs stub did not start in time")
		}
		time.Sleep(10 * time.Millisecond)
	}

	a.Cancel()

	select {
	case err := <-errCh:
		if err == nil || !strings.HasPrefix(err.Error(), "E:cancelled|") {
			t.Fatalf("got %v, want E:cancelled|...", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not abort promptly after Cancel()")
	}

	entries, err := os.ReadDir(inDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "doc.pdf" {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("leftover files after cancel: %v", names)
	}
}

func TestReviewFileHandler(t *testing.T) {
	srv := httptest.NewServer(FileHandler())
	defer srv.Close()

	dir := t.TempDir()
	samplePath := filepath.Join(dir, "sample file%.pdf")
	payload := []byte("%PDF-1.4 sample payload bytes")
	if err := os.WriteFile(samplePath, payload, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("get-valid-file", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/localfile?path=" + url.QueryEscape(samplePath))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		got, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(payload) {
			t.Fatalf("body = %q, want %q", got, payload)
		}
	})

	t.Run("head-valid-file", func(t *testing.T) {
		resp, err := http.Head(srv.URL + "/localfile?path=" + url.QueryEscape(samplePath))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if resp.ContentLength != int64(len(payload)) {
			t.Fatalf("Content-Length = %d, want %d", resp.ContentLength, len(payload))
		}
		got, _ := io.ReadAll(resp.Body)
		if len(got) != 0 {
			t.Fatalf("HEAD body len = %d, want 0", len(got))
		}
	})

	t.Run("relative-and-empty-path", func(t *testing.T) {
		for _, q := range []string{"?path=relative.pdf", ""} {
			resp, err := http.Get(srv.URL + "/localfile" + q)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("query %q status = %d, want 400", q, resp.StatusCode)
			}
		}
	})

	t.Run("directory-and-missing", func(t *testing.T) {
		for _, p := range []string{dir, filepath.Join(dir, "nope.pdf")} {
			resp, err := http.Get(srv.URL + "/localfile?path=" + url.QueryEscape(p))
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusNotFound {
				t.Fatalf("path %q status = %d, want 404", p, resp.StatusCode)
			}
		}
	})

	t.Run("post-method-not-allowed", func(t *testing.T) {
		resp, err := http.Post(srv.URL+"/localfile?path="+url.QueryEscape(samplePath), "text/plain", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("POST status = %d, want 405", resp.StatusCode)
		}
	})
}

// officeDetected reports whether any Office → PDF converter is installed.
func officeDetected() bool {
	for _, bin := range []string{ext.LibreOffice, ext.WordCraft, ext.GridCraft, ext.DeckCraft} {
		if ext.Detect(bin) {
			return true
		}
	}
	return false
}
