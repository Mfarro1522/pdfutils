// Package app exposes the bindings the frontend calls through Wails.
// It validates input and delegates to the tool registry.
package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"pdfutils/internal/apperr"
	"pdfutils/internal/ext"
	"pdfutils/internal/fsout"
	"pdfutils/internal/spool"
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
	"pdfutils/internal/tools/pdfoffice"
	"pdfutils/internal/tools/protect"
	"pdfutils/internal/tools/rotate"
	"pdfutils/internal/tools/split"
	"pdfutils/internal/tools/unlock"
	"pdfutils/internal/tools/watermark"
)

// shutdownWait bounds how long Shutdown waits for a cancelled operation to
// unwind before clearing the job spool.
const shutdownWait = 3 * time.Second

// App holds the state shared by all bound methods.
type App struct {
	ctx       context.Context
	registry  *tools.Registry
	jobs      *spool.Store
	pdfoffice *pdfoffice.Tool
	ocr       *ocr.Tool

	mu          sync.Mutex
	opSeq       uint64
	opCancel    context.CancelFunc
	opDone      chan struct{}
	savedImages map[string]struct{}
}

// New builds the app with every tool registered.
func New() (*App, error) {
	jobs := spool.NewStore()
	pdfOffice := pdfoffice.New(jobs)
	ocrTool := ocr.New(jobs)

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
		pdfOffice,
		ocrTool,
	} {
		if err := r.Register(t); err != nil {
			jobs.Close()
			return nil, fmt.Errorf("app: register %s: %w", t.ID(), err)
		}
	}
	return &App{
		registry:    r,
		jobs:        jobs,
		pdfoffice:   pdfOffice,
		ocr:         ocrTool,
		savedImages: make(map[string]struct{}),
	}, nil
}

// Startup is called by Wails once the runtime is ready.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// Shutdown is called by Wails on exit: any active operation is cancelled and
// awaited briefly before clearing the spool so temp files do not linger.
func (a *App) Shutdown(_ context.Context) {
	a.mu.Lock()
	cancel := a.opCancel
	done := a.opDone
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(shutdownWait):
		}
	}
	a.jobs.Close()
}

func (a *App) startOp() (context.Context, func()) {
	base := a.ctx
	if base == nil {
		base = context.Background()
	}
	ctx, cancel := context.WithCancel(base)
	done := make(chan struct{})

	a.mu.Lock()
	a.opSeq++
	seq := a.opSeq
	prev := a.opCancel
	a.opCancel = cancel
	a.opDone = done
	a.mu.Unlock()

	if prev != nil {
		prev()
	}

	return ctx, func() {
		cancel()
		close(done)
		a.mu.Lock()
		if a.opSeq == seq {
			a.opCancel = nil
			a.opDone = nil
		}
		a.mu.Unlock()
	}
}

// Cancel stops the currently running tool or page conversion, if any.
func (a *App) Cancel() {
	a.mu.Lock()
	cancel := a.opCancel
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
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
		return tools.Result{}, apperr.Format(errors.New("no tool selected"))
	}
	if len(req.Inputs) == 0 {
		return tools.Result{}, apperr.Format(errors.New("no input files"))
	}
	if req.Suffix == "" {
		return tools.Result{}, apperr.Format(errors.New("no output suffix"))
	}
	t, ok := a.registry.Get(toolID)
	if !ok {
		return tools.Result{}, apperr.Format(fmt.Errorf("unknown tool %q", toolID))
	}
	if !t.Available() {
		msg := fmt.Sprintf("tool %q is not available", toolID)
		if dep, ok := t.(tools.Dependent); ok && dep.Dependency() != "" {
			msg = fmt.Sprintf("%s: %s not installed", msg, dep.Dependency())
		}
		return tools.Result{}, apperr.Format(apperr.New(apperr.DependencyMissing, msg))
	}
	for _, in := range req.Inputs {
		if _, err := os.Stat(in); err != nil {
			return tools.Result{}, apperr.Format(err)
		}
	}

	ctx, finish := a.startOp()
	defer finish()

	res, err := t.Run(ctx, req)
	if err != nil {
		return tools.Result{}, apperr.Format(err)
	}
	return res, nil
}

// SaveImage writes one page rendered by pdf.js in the frontend as
// <base>_<suffix>_<index>.<ext> next to the source PDF. One call per
// page keeps the frontend's memory flat. The reserved descriptor stays
// open and the bytes are written through it, so the name can never be
// swapped for a symlink between reserve and write. Wails transports
// the bytes as a base64 string.
func (a *App) SaveImage(input, suffix, format string, index int, data []byte) (tools.Result, error) {
	if input == "" {
		return tools.Result{}, apperr.Format(errors.New("no input file"))
	}
	if len(data) == 0 {
		return tools.Result{}, apperr.Format(errors.New("no image data"))
	}
	if index < 1 {
		return tools.Result{}, apperr.Format(errors.New("page index must be 1-based"))
	}
	ext := ".png"
	if format == "jpg" || format == "jpeg" {
		ext = ".jpg"
	}

	f, err := fsout.CreateExt([]string{input}, fmt.Sprintf("%s_%d", suffix, index), ext)
	if err != nil {
		return tools.Result{}, apperr.Format(err)
	}
	out := f.Name()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		tools.RemoveQuietly(out)
		return tools.Result{}, apperr.Format(fmt.Errorf("save image %d: %w", index, err))
	}
	if err := f.Close(); err != nil {
		tools.RemoveQuietly(out)
		return tools.Result{}, apperr.Format(fmt.Errorf("save image %d: %w", index, err))
	}
	a.mu.Lock()
	if a.savedImages == nil {
		a.savedImages = make(map[string]struct{})
	}
	a.savedImages[out] = struct{}{}
	a.mu.Unlock()
	return tools.Result{Outputs: []string{out}}, nil
}

// DiscardImages removes files previously created by SaveImage in this
// session and forgets them. Any path not created by SaveImage is ignored.
func (a *App) DiscardImages(paths []string) error {
	var firstErr error
	for _, p := range paths {
		a.mu.Lock()
		_, ok := a.savedImages[p]
		if ok {
			delete(a.savedImages, p)
		}
		a.mu.Unlock()
		if !ok {
			continue
		}
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return apperr.Format(fmt.Errorf("discard images: %w", firstErr))
	}
	return nil
}

// BeginJob starts a page-by-page job: the frontend renders each page
// with pdf.js, sends it with ConvertPage or OCRPage, and finishes with
// Run passing the job ID in the options. One call per page keeps the
// frontend's memory flat.
func (a *App) BeginJob() (string, error) {
	job, err := a.jobs.Begin()
	if err != nil {
		return "", apperr.Format(err)
	}
	return job, nil
}

// AbortJob discards a job that will not reach Run.
func (a *App) AbortJob(job string) {
	a.jobs.End(job)
}

// ConvertPage hands one extracted page (1-based index) to the PDF →
// Word/PowerPoint job. Wails transports the images as base64.
func (a *App) ConvertPage(job string, index int, page pdfoffice.Page) error {
	ctx, finish := a.startOp()
	defer finish()
	return apperr.Format(a.pdfoffice.AddPage(ctx, job, index, page))
}

// OCRPage recognizes one page (1-based index) rendered by the frontend
// at the given resolution. It blocks for as long as Tesseract takes.
func (a *App) OCRPage(job string, index, dpi int, lang string, image []byte) error {
	ctx, finish := a.startOp()
	defer finish()
	return apperr.Format(a.ocr.AddPage(ctx, job, index, dpi, lang, image))
}

// OCRLanguages lists the language packs Tesseract has installed: which
// ones exist depends on the system, so the UI cannot hardcode them.
func (a *App) OCRLanguages() ([]string, error) {
	langs, err := ext.TesseractLangs()
	if err != nil {
		return nil, apperr.Format(err)
	}
	return langs, nil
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
		return nil, apperr.Format(fmt.Errorf("app: pick files: %w", err))
	}
	return paths, nil
}

// FileHandler returns an http.Handler for the Wails asset server that streams
// local regular files from GET /localfile?path=<abs> without buffering through RPC.
func FileHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/localfile" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		p := r.URL.Query().Get("path")
		if p == "" || !filepath.IsAbs(p) {
			http.Error(w, "absolute path required", http.StatusBadRequest)
			return
		}
		f, err := os.Open(p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer func() { _ = f.Close() }()
		fi, err := f.Stat()
		if err != nil || !fi.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		http.ServeContent(w, r, fi.Name(), fi.ModTime(), f)
	})
}

// openFailure keeps the code OpenPath already set (no application to open
// the file is a missing dependency) and marks anything else as an external failure.
func openFailure(err error) error {
	if apperr.CodeOf(err) != apperr.Unknown {
		return err
	}
	return apperr.Wrap(apperr.ExternalFailed, err)
}

// OpenFile opens a file with the desktop handler.
func (a *App) OpenFile(path string) error {
	if err := ext.OpenPath(path); err != nil {
		return apperr.Format(openFailure(err))
	}
	return nil
}

// OpenFolder opens the folder containing path.
func (a *App) OpenFolder(path string) error {
	if err := ext.OpenPath(filepath.Dir(path)); err != nil {
		return apperr.Format(openFailure(err))
	}
	return nil
}
