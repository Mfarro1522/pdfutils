package tools_test

// Exercises the registry with the real tool set: unique IDs, the
// no-dependency tools always available and the external-dependent ones
// tracking their binary.

import (
	"testing"

	"pdfutils/internal/ext"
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

func TestRegistryWithRealTools(t *testing.T) {
	jobs := spool.NewStore()
	all := []tools.Tool{
		merge.New(), split.New(), compress.New(), rotate.New(),
		organize.New(), images.New(), watermark.New(), pagenumbers.New(),
		protect.New(), unlock.New(), extract.New(), metadata.New(),
		office.New(), pdfoffice.New(jobs), ocr.New(jobs),
	}

	r := tools.NewRegistry()
	seen := map[string]bool{}
	for _, tool := range all {
		if err := r.Register(tool); err != nil {
			t.Fatalf("register %s: %v", tool.ID(), err)
		}
		if seen[tool.ID()] {
			t.Fatalf("duplicate ID %s", tool.ID())
		}
		seen[tool.ID()] = true

		_, ok := r.Get(tool.ID())
		if !ok {
			t.Fatalf("Get(%s) not found after register", tool.ID())
		}

		switch tool.ID() {
		case "office":
			if tool.Available() != (ext.Detect(ext.LibreOffice) || ext.Detect(ext.WordCraft) ||
				ext.Detect(ext.GridCraft) || ext.Detect(ext.DeckCraft)) {
				t.Fatal("office must follow soffice or ArtCraft detection")
			}
		case "ocr":
			if tool.Available() != ext.Detect(ext.Tesseract) {
				t.Fatal("ocr must follow tesseract detection")
			}
		default:
			if !tool.Available() {
				t.Fatalf("%s must be available without external binaries", tool.ID())
			}
		}
	}
	if got := len(r.List()); got != len(all) {
		t.Fatalf("List() = %d tools, want %d", got, len(all))
	}
}
