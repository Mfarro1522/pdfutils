// Package fsout creates output files next to the input files. It
// never overwrites: names are reserved exclusively at creation time
// and collisions get a " (2)", " (3)"… suffix.
package fsout

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Create atomically reserves an output file next to the first input —
// <dir>/<base>_<suffix><ext>, then " (2)", " (3)"… if taken — and
// returns it open for writing. The name is claimed with O_EXCL, so
// concurrent callers always get distinct files and a symlink planted
// at a candidate name is never followed. The suffix carries the UI
// language (e.g. "unido" in Spanish, "merged" in English).
func Create(inputs []string, suffix string) (*os.File, error) {
	return CreateExt(inputs, suffix, "")
}

// CreateExt is Create with an explicit output extension: when ext is
// empty the extension of the first input is kept, otherwise the given
// one (e.g. ".png") is used.
func CreateExt(inputs []string, suffix, ext string) (*os.File, error) {
	if len(inputs) == 0 {
		return nil, fmt.Errorf("fsout: no input files")
	}
	if suffix == "" || strings.ContainsAny(suffix, `/\`) {
		return nil, fmt.Errorf("fsout: invalid suffix %q", suffix)
	}
	first := inputs[0]
	inExt := filepath.Ext(first)
	base := strings.TrimSuffix(filepath.Base(first), inExt)
	if ext == "" {
		ext = inExt
	}
	dir := filepath.Dir(first)

	candidate := filepath.Join(dir, fmt.Sprintf("%s_%s%s", base, suffix, ext))
	for n := 2; ; n++ {
		f, err := os.OpenFile(candidate, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			candidate = filepath.Join(dir, fmt.Sprintf("%s_%s (%d)%s", base, suffix, n, ext))
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("fsout: create %s: %w", candidate, err)
		}
		return f, nil
	}
}
