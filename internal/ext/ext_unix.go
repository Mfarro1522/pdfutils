//go:build !windows

package ext

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"pdfutils/internal/apperr"
)

// xdgOpen hands a path to the desktop's default application.
const xdgOpen = "xdg-open"

func lookup(bin string) (string, error) {
	return exec.LookPath(bin)
}

// runTree runs cmd in its own process group, so cancelling kills any
// helper processes it spawned (e.g. soffice.bin or shell wrappers).
func runTree(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
			return err
		}
		return os.ErrProcessDone
	}
	return cmd.Run()
}

func openPath(path string) error {
	if _, err := exec.LookPath(xdgOpen); err != nil {
		return apperr.Wrap(apperr.DependencyMissing, fmt.Errorf("ext: %s not found", xdgOpen))
	}
	cmd := exec.Command(xdgOpen, path)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("ext: open %s: %w", path, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
