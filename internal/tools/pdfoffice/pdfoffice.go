// Package pdfoffice implements the "PDF → Word / PowerPoint" tool
// without external dependencies: pdf.js reads each page in the frontend,
// this package infers the structure (paragraphs, headings, lists,
// columns) and writes the Office package with the standard library.
//
// A PDF only stores glyphs at positions, so the structure is a best
// guess. Word gets a reflowed document; PowerPoint gets one slide per
// page with every element where it was.
package pdfoffice

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"pdfutils/internal/apperr"
	"pdfutils/internal/fsout"
	"pdfutils/internal/spool"
	"pdfutils/internal/tools"
)

// Output formats, also the extensions of the files they produce.
const (
	FormatDOCX = "docx"
	FormatPPTX = "pptx"
)

// Tool converts the pages spooled in a job.
type Tool struct {
	jobs *spool.Store
}

// New returns the pdfoffice tool.
func New(jobs *spool.Store) *Tool { return &Tool{jobs: jobs} }

func (*Tool) ID() string      { return "pdfoffice" }
func (*Tool) Available() bool { return true }

// storedPage is a page in the job's folder, with its images already out
// of the JSON and as files of their own.
type storedPage struct {
	Page       Page     `json:"page"`
	Background string   `json:"background,omitempty"`
	Images     []string `json:"images,omitempty"`
}

// AddPage spools one extracted page. Pages are written to disk right
// away, so a long document does not pile up in memory.
func (t *Tool) AddPage(ctx context.Context, job string, index int, page Page) error {
	if err := ctx.Err(); err != nil {
		return apperr.FromContext(fmt.Errorf("pdfoffice: %w", err))
	}
	dir, err := t.jobs.Dir(job)
	if err != nil {
		return fmt.Errorf("pdfoffice: %w", err)
	}
	if index < 1 {
		return fmt.Errorf("pdfoffice: page index must be 1-based")
	}
	if page.Width <= 0 || page.Height <= 0 {
		return fmt.Errorf("pdfoffice: page %d has no size", index)
	}

	stored := storedPage{}
	if len(page.Background) > 0 {
		name := fmt.Sprintf("page-%06d-bg", index)
		if stored.Background, err = writeImage(dir, name, page.Background); err != nil {
			return fmt.Errorf("pdfoffice: page %d: %w", index, err)
		}
		page.Background = nil
	}
	images := make([]Image, 0, len(page.Images))
	for i, img := range page.Images {
		if img.Width <= 0 || img.Height <= 0 {
			continue
		}
		name := fmt.Sprintf("page-%06d-img%d", index, i)
		file, err := writeImage(dir, name, img.Data)
		if err != nil {
			return fmt.Errorf("pdfoffice: page %d: %w", index, err)
		}
		img.Data = nil
		images = append(images, img)
		stored.Images = append(stored.Images, file)
	}
	page.Images = images
	stored.Page = page

	data, err := json.Marshal(stored)
	if err != nil {
		return fmt.Errorf("pdfoffice: page %d: %w", index, err)
	}
	path := filepath.Join(dir, fmt.Sprintf("page-%06d.json", index))
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("pdfoffice: page %d: %w", index, err)
	}
	return nil
}

// writeImage saves an image under the extension its bytes prove; the
// name of the file is ours, never something the caller supplied.
func writeImage(dir, name string, data []byte) (string, error) {
	var ext string
	switch {
	case strings.HasPrefix(string(data), "\x89PNG"):
		ext = ".png"
	case strings.HasPrefix(string(data), "\xff\xd8\xff"):
		ext = ".jpg"
	default:
		return "", fmt.Errorf("image is neither PNG nor JPEG")
	}
	file := name + ext
	if err := os.WriteFile(filepath.Join(dir, file), data, 0o600); err != nil {
		return "", err
	}
	return file, nil
}

func loadPages(dir string) ([]Page, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "page-*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	pages := make([]Page, 0, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var stored storedPage
		if err := json.Unmarshal(data, &stored); err != nil {
			return nil, err
		}
		page := stored.Page
		if stored.Background != "" {
			page.backgroundFile = filepath.Join(dir, stored.Background)
		}
		for i := range page.Images {
			page.Images[i].file = filepath.Join(dir, stored.Images[i])
		}
		pages = append(pages, page)
	}
	return pages, nil
}

// Run writes <base>_<suffix>.<format> next to the input from the job's
// pages and ends the job. Info reports how many pages had no text, so
// the UI can point out that those stayed as pictures.
func (t *Tool) Run(ctx context.Context, req tools.Request) (tools.Result, error) {
	job := req.String("job", "")
	defer t.jobs.End(job)

	if err := ctx.Err(); err != nil {
		return tools.Result{}, apperr.FromContext(fmt.Errorf("pdfoffice: %w", err))
	}
	dir, err := t.jobs.Dir(job)
	if err != nil {
		return tools.Result{}, fmt.Errorf("pdfoffice: %w", err)
	}
	var write func(io.Writer, []Page) error
	format := req.String("format", "")
	switch format {
	case FormatDOCX:
		write = writeDOCX
	case FormatPPTX:
		write = writePPTX
	default:
		return tools.Result{}, fmt.Errorf("pdfoffice: unknown format %q", format)
	}
	pages, err := loadPages(dir)
	if err != nil {
		return tools.Result{}, fmt.Errorf("pdfoffice: %w", err)
	}
	if len(pages) == 0 {
		return tools.Result{}, fmt.Errorf("pdfoffice: no pages")
	}

	f, err := fsout.CreateExt(req.Inputs, req.Suffix, "."+format)
	if err != nil {
		return tools.Result{}, err
	}
	out := f.Name()
	err = write(f, pages)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		tools.RemoveQuietly(out)
		return tools.Result{}, err
	}
	return tools.Result{
		Outputs: []string{out},
		Info:    map[string]any{"pagesWithoutText": countTextless(pages)},
	}, nil
}

func countTextless(pages []Page) int {
	count := 0
	for _, page := range pages {
		hasText := false
		for _, r := range page.Runs {
			if strings.TrimSpace(r.Text) != "" {
				hasText = true
				break
			}
		}
		if !hasText {
			count++
		}
	}
	return count
}
