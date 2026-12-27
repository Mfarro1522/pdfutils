package ext

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"pdfutils/internal/apperr"
	"pdfutils/internal/fakebin"
)

func TestMain(m *testing.M) {
	os.Exit(fakebin.Main(m, fakebin.Handlers{
		"fail": func([]string) int { return 3 },
		"langs": func([]string) int {
			fmt.Println("List of available languages in \"/usr/share/tessdata/\" (4):")
			fmt.Print("eng\nosd\nspa\nequ\n")
			return 0
		},
		"hang": func(args []string) int {
			if len(args) == 0 {
				time.Sleep(30 * time.Second)
			}
			return 0
		},
		// Starts a helper that keeps growing a file, and waits for it.
		"parent": func(args []string) int {
			cmd := exec.Command("helper", args...)
			cmd.Stdout = os.Stdout
			if err := cmd.Run(); err != nil {
				return 1
			}
			return 0
		},
		"helper": func(args []string) int {
			for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
				f, err := os.OpenFile(args[0], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
				if err != nil {
					return 1
				}
				_, _ = f.WriteString("x")
				_ = f.Close()
			}
			return 0
		},
	}))
}

func TestDetectFound(t *testing.T) {
	fakebin.Isolate(t)
	fakebin.Install(t, Ghostscript, "fail")
	if !Detect(Ghostscript) {
		t.Fatal("gs should be detected when present on PATH")
	}
}

func TestDetectMissing(t *testing.T) {
	fakebin.Isolate(t)
	if Detect(Ghostscript) {
		t.Fatal("gs should not be detected on an empty PATH")
	}
}

func TestTesseractLangsSkipsHeaderAndHelperModels(t *testing.T) {
	fakebin.Isolate(t)
	fakebin.Install(t, Tesseract, "langs")
	got, err := TesseractLangs()
	if err != nil {
		t.Fatalf("TesseractLangs: %v", err)
	}
	if len(got) != 2 || got[0] != "eng" || got[1] != "spa" {
		t.Fatalf("got %v, want [eng spa]", got)
	}
}

func TestTesseractLangsWithoutBinaryIsEmpty(t *testing.T) {
	fakebin.Isolate(t)
	got, err := TesseractLangs()
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v (%v), want an empty list", got, err)
	}
}

func TestTesseractLangsReportsFailure(t *testing.T) {
	fakebin.Isolate(t)
	fakebin.Install(t, Tesseract, "fail")
	if _, err := TesseractLangs(); err == nil {
		t.Fatal("a failing tesseract must report the error")
	}
}

func TestDetectAll(t *testing.T) {
	fakebin.Isolate(t)
	fakebin.Install(t, Tesseract, "fail")
	got := DetectAll()
	if got.Tesseract != true {
		t.Error("tesseract should be true")
	}
	if got.Ghostscript || got.LibreOffice {
		t.Errorf("ghostscript/libreoffice should be false, got %+v", got)
	}
}

// installHang installs a stub that never finishes on its own. It runs it
// once first: antivirus software scans a new executable on its first
// start, which can take seconds and is not what these tests measure.
func installHang(t *testing.T) {
	t.Helper()
	fakebin.Install(t, "hang", "hang")
	if _, err := Invoke(context.Background(), "hang", "warm up"); err != nil {
		t.Fatal(err)
	}
}

func TestReviewInvokeCancel(t *testing.T) {
	installHang(t)
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(80*time.Millisecond, cancel)

	start := time.Now()
	_, err := Invoke(ctx, "hang")
	elapsed := time.Since(start)

	if elapsed >= 2*time.Second {
		t.Fatalf("Invoke took %v after cancel, want < 2s", elapsed)
	}
	if err == nil {
		t.Fatal("cancelled Invoke must fail")
	}
	if got := apperr.CodeOf(err); got != apperr.Cancelled {
		t.Fatalf("CodeOf(err) = %q, want %q (%v)", got, apperr.Cancelled, err)
	}
}

func TestReviewInvokeTimeout(t *testing.T) {
	installHang(t)
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := Invoke(ctx, "hang")
	elapsed := time.Since(start)

	if elapsed >= 2*time.Second {
		t.Fatalf("Invoke took %v after timeout, want < 2s", elapsed)
	}
	if err == nil {
		t.Fatal("timed-out Invoke must fail")
	}
	if got := apperr.CodeOf(err); got != apperr.Timeout {
		t.Fatalf("CodeOf(err) = %q, want %q (%v)", got, apperr.Timeout, err)
	}
}

func fileSize(t *testing.T, path string) int64 {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return fi.Size()
}

// soffice and friends do the work in a helper process: cancelling must
// not leave it running.
func TestInvokeCancelKillsTheWholeTree(t *testing.T) {
	fakebin.Install(t, "parent", "parent")
	fakebin.Install(t, "helper", "helper")
	beat := filepath.Join(t.TempDir(), "beat")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := Invoke(ctx, "parent", beat)
		done <- err
	}()
	for deadline := time.Now().Add(20 * time.Second); fileSize(t, beat) == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the helper did not start in time")
		}
	}
	cancel()
	if err := <-done; apperr.CodeOf(err) != apperr.Cancelled {
		t.Fatalf("err = %v, want cancelled", err)
	}

	time.Sleep(200 * time.Millisecond)
	before := fileSize(t, beat)
	time.Sleep(300 * time.Millisecond)
	if after := fileSize(t, beat); after != before {
		t.Fatalf("the helper is still alive: its file grew from %d to %d bytes", before, after)
	}
}

func TestInvokeMissingBinary(t *testing.T) {
	fakebin.Isolate(t)
	if _, err := Invoke(context.Background(), Tesseract); apperr.CodeOf(err) != apperr.DependencyMissing {
		t.Fatalf("err = %v, want dependency_missing", err)
	}
}
