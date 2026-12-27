package ext

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"pdfutils/internal/apperr"
)

// location says how to find a tool on Windows: the executable names to
// try on PATH, then the places its installer uses, relative to the
// program folders. None of these installers touches PATH.
type location struct {
	names []string
	globs []string
}

var locations = map[string]location{
	Ghostscript: {
		names: []string{"gswin64c", "gswin32c", "gs"},
		globs: []string{`gs\gs*\bin\gswin64c.exe`, `gs\gs*\bin\gswin32c.exe`},
	},
	LibreOffice: {
		names: []string{"soffice"},
		// soffice.com is the console launcher: unlike soffice.exe, it
		// writes its messages to our pipe.
		globs: []string{`LibreOffice*\program\soffice.com`},
	},
	Tesseract: {
		names: []string{"tesseract"},
		globs: []string{`Tesseract-OCR\tesseract.exe`},
	},
	WordCraft: {names: []string{WordCraft}, globs: []string{`ArtCraft\WordCraft\wordcraft-cli.exe`}},
	GridCraft: {names: []string{GridCraft}, globs: []string{`ArtCraft\GridCraft\gridcraft-cli.exe`}},
	DeckCraft: {names: []string{DeckCraft}, globs: []string{`ArtCraft\DeckCraft\deckcraft-cli.exe`}},
}

// lookup resolves bin to an executable: PATH first, then the standard
// install folders.
func lookup(bin string) (string, error) {
	loc, ok := locations[bin]
	if !ok {
		loc = location{names: []string{bin}}
	}
	for _, name := range loc.names {
		// Batch files would run through cmd.exe, which reinterprets the
		// arguments; user paths must never reach a shell.
		if p, err := exec.LookPath(name); err == nil && !isBatch(p) {
			return p, nil
		}
	}
	for _, dir := range programDirs() {
		for _, glob := range loc.globs {
			matches, err := filepath.Glob(filepath.Join(dir, glob))
			if err == nil && len(matches) > 0 {
				return newest(matches), nil
			}
		}
	}
	return "", fmt.Errorf("%s: %w", bin, exec.ErrNotFound)
}

func isBatch(path string) bool {
	e := strings.ToLower(filepath.Ext(path))
	return e == ".bat" || e == ".cmd"
}

// programDirs lists the machine-wide and per-user program folders.
func programDirs() []string {
	var dirs []string
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if d := os.Getenv(env); d != "" {
			dirs = append(dirs, d)
		}
	}
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		dirs = append(dirs, filepath.Join(d, "Programs"))
	}
	return dirs
}

// newest picks the highest version among side-by-side installs, whose
// folders only differ in the version (gs9.56.1, gs10.05.1): the longer
// path has the longer major number.
func newest(paths []string) string {
	best := paths[0]
	for _, p := range paths[1:] {
		if len(p) > len(best) || (len(p) == len(best) && p > best) {
			best = p
		}
	}
	return best
}

// runTree runs cmd inside a job object, so cancelling kills any helper
// processes it spawned (e.g. soffice.bin). Closing the job kills them
// too, which also covers pdfutils itself dying halfway.
func runTree(cmd *exec.Cmd) error {
	job, err := newKillJob()
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(job) }()

	cmd.SysProcAttr = &windows.SysProcAttr{
		// Without this every console tool flashes a terminal window.
		CreationFlags: windows.CREATE_NO_WINDOW,
	}
	cmd.Cancel = func() error {
		_ = cmd.Process.Kill()
		return windows.TerminateJobObject(job, 1)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	// The child joins the job right after it starts, before it can load
	// and spawn helpers of its own. This fails if it already finished,
	// and then there is nothing left to kill.
	_ = cmd.Process.WithHandle(func(h uintptr) {
		_ = windows.AssignProcessToJobObject(job, windows.Handle(h))
	})
	return cmd.Wait()
}

// newKillJob creates a job object that kills its processes when closed.
func newKillJob() (windows.Handle, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return 0, fmt.Errorf("create job object: %w", err)
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		_ = windows.CloseHandle(job)
		return 0, fmt.Errorf("configure job object: %w", err)
	}
	return job, nil
}

func openPath(path string) error {
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fmt.Errorf("ext: open %s: %w", path, err)
	}
	// Shell extensions may need COM, which is set up per thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE); err == nil {
		defer windows.CoUninitialize()
	}
	err = windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), file, nil, nil, windows.SW_SHOWNORMAL)
	if errors.Is(err, windows.ERROR_NO_ASSOCIATION) {
		return apperr.Wrap(apperr.DependencyMissing, fmt.Errorf("ext: open %s: %w", path, err))
	}
	if err != nil {
		return fmt.Errorf("ext: open %s: %w", path, err)
	}
	return nil
}
