// Package fakebin installs stand-ins for the optional external binaries
// in tests. A stand-in is a copy of the running test binary that runs a
// Go handler instead of the tests, so the same stub works on every
// system without a shell.
//
// A package that uses it hands its handlers to Main from TestMain:
//
//	func TestMain(m *testing.M) {
//		os.Exit(fakebin.Main(m, fakebin.Handlers{"fail": func([]string) int { return 1 }}))
//	}
package fakebin

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Handler plays the external binary: it gets its arguments and returns
// its exit code.
type Handler func(args []string) int

// Handlers are the stubs of a test package, by name.
type Handlers map[string]Handler

// sidecar is the extension of the file next to a stand-in that names
// its handler.
const sidecar = ".handler"

// runner is the part of testing.M that Main needs.
type runner interface{ Run() int }

// Main runs the handler when the process is a stand-in, and the tests
// otherwise. It returns the exit code.
func Main(m runner, handlers Handlers) int {
	exe, err := os.Executable()
	if err != nil {
		return m.Run()
	}
	name, err := os.ReadFile(exe + sidecar)
	if err != nil {
		return m.Run()
	}
	h, ok := handlers[string(name)]
	if !ok {
		fmt.Fprintf(os.Stderr, "fakebin: unknown handler %q\n", name)
		return 127
	}
	return h(os.Args[1:])
}

// Isolate hides every external binary of the machine from the test: it
// empties PATH and, for Windows, the standard program folders.
func Isolate(t testing.TB) {
	t.Helper()
	empty := t.TempDir()
	for _, env := range []string{"PATH", "ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		t.Setenv(env, empty)
	}
}

// Install puts a stand-in called bin first on PATH and returns its
// folder. Call Isolate before to hide the real binaries.
func Install(t testing.TB, bin, handler string) string {
	t.Helper()
	dir := t.TempDir()
	InstallAt(t, filepath.Join(dir, bin), handler)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

// InstallAt writes a stand-in to path, adding ".exe" on Windows when it
// has no executable extension, and returns the final path.
func InstallAt(t testing.TB, path, handler string) string {
	t.Helper()
	if e := filepath.Ext(path); runtime.GOOS == "windows" && e != ".exe" && e != ".com" {
		path += ".exe"
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(exe, path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+sidecar, []byte(handler), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// CopyFile is what most handlers do: produce their output from a fixture.
// It returns the exit code.
func CopyFile(src, dst string) int {
	if err := copyFile(src, dst); err != nil {
		fmt.Fprintln(os.Stderr, "fakebin:", err)
		return 1
	}
	return 0
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
