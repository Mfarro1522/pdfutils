// Package app exposes the bindings the frontend calls through Wails.
// It validates input and delegates to the tool registry.
package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"pdfutils/internal/ext"
	"pdfutils/internal/fsout"
	"pdfutils/internal/tools"
	"pdfutils/internal/tools/compress"
	"pdfutils/internal/tools/extract"
	"pdfutils/internal/tools/images"
	"pdfutils/internal/tools/merge"
	"pdfutils/internal/tools/metadata"
	"pdfutils/internal/tools/ocr"
	"pdfutils/internal/tools/office"
	"pdfutils/internal/tools/organize"
	"pdfutils/internal/tools/pagenumbers"
	"pdfutils/internal/tools/protect"
	"pdfutils/internal/tools/rotate"
	"pdfutils/internal/tools/split"
	"pdfutils/internal/tools/unlock"
	"pdfutils/internal/tools/watermark"
)

// maxReadBytes caps file reads for thumbnails (100 MB).
const maxReadBytes = 100 << 20

// App holds the state shared by all bound methods.
type App struct {
	ctx      context.Context
	registry *tools.Registry
}

// New builds the app with every tool registered.
func New() *App {
	r := tools.NewRegistry()
	for _, t := range []tools.Tool{
		merge.New(),
		split.New(),
		compress.New(),
		rotate.New(),
		organize.New(),
		images.New(),
		watermark.New(),
		pagenumbers.New(),
		protect.New(),
		unlock.New(),
		extract.New(),
		metadata.New(),
		office.New(),
		ocr.New(),
	} {
		if err := r.Register(t); err != nil {
			panic(fmt.Sprintf("app: register %s: %v", t.ID(), err))
		}
	}
	return &App{registry: r}
}

// Startup is called by Wails once the runtime is ready.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// ToolInfo describes a registered tool for the UI.
type ToolInfo struct {
	ID        string `json:"id"`
	Available bool   `json:"available"`
	// Missing names the external dependency for unavailable tools.
	Missing string `json:"missing,omitempty"`
}

// Tools lists the registered tools in registration order.
func (a *App) Tools() []ToolInfo {
	list := a.registry.List()
	infos := make([]ToolInfo, 0, len(list))
	for _, t := range list {
		info := ToolInfo{ID: t.ID(), Available: t.Available()}
		if !info.Available {
			if dep, ok := t.(tools.Dependent); ok {
				info.Missing = dep.Dependency()
			}
		}
		infos = append(infos, info)
	}
	return infos
}

// Run executes the tool with the given ID. It is synchronous on the Go
// side; the Wails promise keeps the UI responsive with a spinner.
func (a *App) Run(toolID string, req tools.Request) (tools.Result, error) {
	if toolID == "" {
		return tools.Result{}, errors.New("no tool selected")
	}
	if len(req.Inputs) == 0 {
		return tools.Result{}, errors.New("no input files")
	}
	if req.Suffix == "" {
		return tools.Result{}, errors.New("no output suffix")
	}
	t, ok := a.registry.Get(toolID)
	if !ok {
		return tools.Result{}, fmt.Errorf("unknown tool %q", toolID)
	}
	if !t.Available() {
		return tools.Result{}, fmt.Errorf("tool %q is not available", toolID)
	}
	return t.Run(req)
}

// SaveImage writes one page rendered by pdf.js in the frontend as
// <base>_<suffix>_<index>.<ext> next to the source PDF. One call per
// page keeps the frontend's memory flat. The reserved descriptor stays
// open and the bytes are written through it, so the name can never be
// swapped for a symlink between reserve and write. Wails transports
// the bytes as a base64 string.
func (a *App) SaveImage(input, suffix, format string, index int, data []byte) (tools.Result, error) {
	if input == "" {
		return tools.Result{}, errors.New("no input file")
	}
	if len(data) == 0 {
		return tools.Result{}, errors.New("no image data")
	}
	if index < 1 {
		return tools.Result{}, errors.New("page index must be 1-based")
	}
	ext := ".png"
	if format == "jpg" || format == "jpeg" {
		ext = ".jpg"
	}

	f, err := fsout.CreateExt([]string{input}, fmt.Sprintf("%s_%d", suffix, index), ext)
	if err != nil {
		return tools.Result{}, err
	}
	out := f.Name()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		tools.RemoveQuietly(out)
		return tools.Result{}, fmt.Errorf("save image %d: %w", index, err)
	}
	if err := f.Close(); err != nil {
		tools.RemoveQuietly(out)
		return tools.Result{}, fmt.Errorf("save image %d: %w", index, err)
	}
	return tools.Result{Outputs: []string{out}}, nil
}

// Externals reports which optional external binaries exist, so the UI
// can offer (or grey out) Ghostscript-only options.
func (a *App) Externals() ext.Availability {
	return ext.DetectAll()
}

// PickFiles opens the native multiple-file dialog.
func (a *App) PickFiles(title string, filters []runtime.FileFilter) ([]string, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   title,
		Filters: filters,
	})
	if err != nil {
		return nil, fmt.Errorf("app: pick files: %w", err)
	}
	return paths, nil
}

// ReadFile returns the bytes of a local file so the frontend can
// render thumbnails with pdf.js.
func (a *App) ReadFile(path string) ([]byte, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("app: stat %s: %w", path, err)
	}
	if fi.Size() > maxReadBytes {
		return nil, fmt.Errorf("app: %s is too large to preview (%d MB)",
			filepath.Base(path), fi.Size()>>20)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("app: read %s: %w", path, err)
	}
	return data, nil
}

// OpenFile opens a file with the desktop handler.
func (a *App) OpenFile(path string) error {
	return ext.OpenPath(path)
}

// OpenFolder opens the folder containing path.
func (a *App) OpenFolder(path string) error {
	return ext.OpenPath(filepath.Dir(path))
}
