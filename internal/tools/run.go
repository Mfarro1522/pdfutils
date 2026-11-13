package tools

import (
	"fmt"
	"io"
	"os"

	"pdfutils/internal/fsout"
)

// RunToNewFile reserves <base>_<suffix><ext> next to the first input
// (fsout collision rules, never overwriting) and lets fn write it. The
// reservation is removed when fn fails or leaves the file empty.
func RunToNewFile(req Request, fn func(outPath string) error) (Result, error) {
	f, err := fsout.Create(req.Inputs, req.Suffix)
	if err != nil {
		return Result{}, err
	}
	path := f.Name()
	closeFile(f)

	if err := fn(path); err != nil {
		_ = os.Remove(path)
		return Result{}, err
	}
	if err := checkWritten(path); err != nil {
		_ = os.Remove(path)
		return Result{}, err
	}
	return Result{Outputs: []string{path}}, nil
}

// ReserveNamed reserves <base>_<suffix>_<name><ext> for tools that
// produce several files (e.g. split). Callers must clean up the
// reserved file when they fail to fill it.
func ReserveNamed(req Request, name string) (*os.File, error) {
	return fsout.CreateExt(req.Inputs, req.Suffix+"_"+name, "")
}

// ReserveOutput reserves <base>_<suffix><ext> (fsout collision rules).
func ReserveOutput(req Request) (*os.File, error) {
	return fsout.Create(req.Inputs, req.Suffix)
}

// ReservePDF reserves <base>_<suffix>.pdf regardless of the input
// extension (image imports, image saves).
func ReservePDF(req Request) (*os.File, error) {
	return fsout.CreateExt(req.Inputs, req.Suffix, ".pdf")
}

// MoveOver renames src onto dst (the caller's empty reservation) and
// falls back to streaming copy+remove across filesystems.
func MoveOver(src, dst string) error {
	return moveOver(src, dst, os.Rename)
}

func moveOver(src, dst string, rename func(string, string) error) error {
	if err := rename(src, dst); err == nil {
		return nil
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		_ = in.Close()
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	_ = in.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Remove(src)
}

// RemoveQuietly removes reserved-but-unused output files after a
// failed multi-output run.
func RemoveQuietly(paths ...string) {
	for _, p := range paths {
		_ = os.Remove(p)
	}
}

func closeFile(f *os.File) {
	_ = f.Close()
}

func checkWritten(path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("tools: output %s: %w", path, err)
	}
	if fi.Size() == 0 {
		return fmt.Errorf("tools: output %s: engine wrote no data", path)
	}
	return nil
}
