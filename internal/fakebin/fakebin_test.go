package fakebin

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	os.Exit(Main(m, Handlers{
		"copy": func(args []string) int { return CopyFile(args[0], args[1]) },
		"exit": func([]string) int { return 3 },
	}))
}

func TestInstalledStandInRunsItsHandler(t *testing.T) {
	Isolate(t)
	Install(t, "tool", "copy")

	src, dst := filepath.Join(t.TempDir(), "in 1"), filepath.Join(t.TempDir(), "out 1")
	if err := os.WriteFile(src, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("tool", src, dst).CombinedOutput(); err != nil {
		t.Fatalf("tool: %v: %s", err, out)
	}
	if got, err := os.ReadFile(dst); err != nil || string(got) != "data" {
		t.Fatalf("got %q (%v)", got, err)
	}
	if err := exec.Command("tool", filepath.Join(t.TempDir(), "missing"), dst).Run(); err == nil {
		t.Fatal("a failing handler must fail the process")
	}
}

func TestExitCodeAndUnknownHandler(t *testing.T) {
	Isolate(t)
	Install(t, "exits", "exit")
	Install(t, "broken", "nope")
	for bin, want := range map[string]int{"exits": 3, "broken": 127} {
		cmd := exec.Command(bin)
		if err := cmd.Run(); err == nil || cmd.ProcessState.ExitCode() != want {
			t.Fatalf("%s: err = %v, want exit code %d", bin, err, want)
		}
	}
}

func TestIsolateHidesTheMachine(t *testing.T) {
	Isolate(t)
	if p, err := exec.LookPath("go"); err == nil {
		t.Fatalf("found %s on an isolated PATH", p)
	}
}
