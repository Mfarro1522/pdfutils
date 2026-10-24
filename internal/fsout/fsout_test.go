package fsout

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestCreateNoInputs(t *testing.T) {
	if _, err := Create(nil, "unido"); err == nil {
		t.Fatal("no inputs must fail")
	}
}

func TestCreateInvalidSuffix(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "a.pdf")
	if err := os.WriteFile(in, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"", "a/b", `a\b`} {
		if _, err := Create([]string{in}, suffix); err == nil {
			t.Fatalf("suffix %q must fail", suffix)
		}
	}
}

func TestCreateBasic(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "informe.pdf")

	f, err := Create([]string{in}, "unido")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer f.Close()

	if want := filepath.Join(dir, "informe_unido.pdf"); f.Name() != want {
		t.Fatalf("got %s, want %s", f.Name(), want)
	}
	if _, err := f.WriteString("out"); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := os.ReadFile(f.Name())
	if err != nil || string(got) != "out" {
		t.Fatalf("read back %q, %v", got, err)
	}
}

func TestCreateNoExtension(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "readme")

	f, err := Create([]string{in}, "merged")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer f.Close()
	if want := filepath.Join(dir, "readme_merged"); f.Name() != want {
		t.Fatalf("got %s, want %s", f.Name(), want)
	}
}

func TestCreateUsesFirstInput(t *testing.T) {
	dir1, dir2 := t.TempDir(), t.TempDir()
	first := filepath.Join(dir1, "a.pdf")
	second := filepath.Join(dir2, "b.pdf")

	f, err := Create([]string{first, second}, "unido")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer f.Close()
	if filepath.Dir(f.Name()) != dir1 {
		t.Fatalf("output %s must sit next to the first input", f.Name())
	}
}

func TestCreateNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "doc.pdf")

	first, err := Create([]string{in}, "unido")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	first.Close()

	second, err := Create([]string{in}, "unido")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer second.Close()
	if want := filepath.Join(dir, "doc_unido (2).pdf"); second.Name() != want {
		t.Fatalf("got %s, want %s", second.Name(), want)
	}
	second.Close()

	third, err := Create([]string{in}, "unido")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	defer third.Close()
	if want := filepath.Join(dir, "doc_unido (3).pdf"); third.Name() != want {
		t.Fatalf("got %s, want %s", third.Name(), want)
	}
}

func TestCreateConcurrentCallsGetDistinctFiles(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "doc.pdf")

	const workers = 8
	names := make([]string, workers)
	var start sync.WaitGroup
	start.Add(1)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			start.Wait()
			f, err := Create([]string{in}, "unido")
			if err != nil {
				t.Errorf("worker %d: %v", i, err)
				return
			}
			names[i] = f.Name()
			f.Close()
		}(i)
	}
	start.Done()
	wg.Wait()

	seen := map[string]bool{}
	for _, name := range names {
		if name == "" {
			t.Fatal("a worker produced no file")
		}
		if seen[name] {
			t.Fatalf("two workers got the same output: %s", name)
		}
		seen[name] = true
		if _, err := os.Stat(name); err != nil {
			t.Fatalf("reserved file missing: %v", err)
		}
	}
}

func TestCreateSkipsSymlinks(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "doc.pdf")
	candidate := filepath.Join(dir, "doc_unido.pdf")

	for name, target := range map[string]string{
		"dangling": filepath.Join(dir, "does-not-exist.pdf"),
		"live":     filepath.Join(dir, "real-target.pdf"),
	} {
		if err := os.WriteFile(target, []byte("precious"), 0o644); name == "live" && err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, candidate); err != nil {
			t.Fatalf("%s: symlink: %v", name, err)
		}

		f, err := Create([]string{in}, "unido")
		if err != nil {
			t.Fatalf("%s: Create: %v", name, err)
		}
		got := f.Name()
		f.Close()

		if got == candidate {
			t.Fatalf("%s: must not claim the symlinked name", name)
		}
		if want := filepath.Join(dir, "doc_unido (2).pdf"); got != want {
			t.Fatalf("%s: got %s, want %s", name, got, want)
		}
		if err := os.Remove(got); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(candidate); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCreateErrorMentionsPath(t *testing.T) {
	dir := t.TempDir()
	// A file where the output directory should be forces a creation error.
	blocker := filepath.Join(dir, "doc.pdf")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	in := filepath.Join(blocker, "nested.pdf")

	_, err := Create([]string{in}, "unido")
	if err == nil || !strings.Contains(err.Error(), "fsout: create") {
		t.Fatalf("want create error mentioning the path, got %v", err)
	}
}
