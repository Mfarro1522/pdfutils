package pdfoffice

import (
	"fmt"
	"testing"
)

// numbered makes pages with a running header and a page number.
func numbered(pages, first int) []Page {
	out := make([]Page, 0, pages)
	for i := range pages {
		runs := concat([]Run{
			run("Manual de usuario", leftEdge, 40, 10),
			run(fmt.Sprint(first+i), 535, 40, 10),
		}, bodyLines(300, 3))
		out = append(out, letter(runs...))
	}
	return out
}

func TestHeaderBecomesFurnitureWithPageField(t *testing.T) {
	doc := analyze(numbered(4, 1), true)
	if len(doc.header) != 1 {
		t.Fatalf("header = %+v", doc.header)
	}
	if doc.firstNumber != 1 || doc.titlePage {
		t.Errorf("first %d title %v", doc.firstNumber, doc.titlePage)
	}
	for _, text := range allText(doc) {
		if text == "Manual de usuario" {
			t.Error("header left in the text")
		}
	}
}

func TestNumberingStartingLaterKeepsItsCount(t *testing.T) {
	doc := analyze(numbered(4, 5), true)
	if doc.firstNumber != 5 {
		t.Errorf("firstNumber = %d", doc.firstNumber)
	}
}

func TestCoverWithoutHeaderIsTitlePage(t *testing.T) {
	pages := append([]Page{letter(run("Portada del libro", 200, 300, 24))}, numbered(4, 1)...)
	doc := analyze(pages, true)
	if !doc.titlePage || doc.firstNumber != 0 {
		t.Errorf("title %v first %d", doc.titlePage, doc.firstNumber)
	}
	parts := docxParts(t, pages...)
	if !contains(parts["word/document.xml"], "<w:titlePg/>") {
		t.Error("no titlePg")
	}
	if !contains(parts["word/document.xml"], `<w:pgNumType w:start="0"/>`) {
		t.Error("no pgNumType")
	}
}

func TestLonePageNumberLeavesTheText(t *testing.T) {
	var pages []Page
	for i := range 3 {
		pages = append(pages, letter(concat(bodyLines(100, 3), []Run{run(fmt.Sprint(i+1), 300, 750, 10)})...))
	}
	doc := analyze(pages, true)
	for _, text := range allText(doc) {
		if text == "1" || text == "2" || text == "3" {
			t.Errorf("page number in the text: %q", allText(doc))
		}
	}
}

func TestRomanPageNumbersLeaveTheTextWithoutField(t *testing.T) {
	var pages []Page
	for i, n := range []string{"i", "ii", "iii"} {
		_ = i
		pages = append(pages, letter(concat(bodyLines(100, 3), []Run{run(n, 300, 750, 10)})...))
	}
	doc := analyze(pages, true)
	for _, text := range allText(doc) {
		if text == "i" || text == "ii" || text == "iii" {
			t.Errorf("number in the text: %q", allText(doc))
		}
	}
	if len(doc.footer) != 0 {
		t.Errorf("footer = %+v", doc.footer)
	}
}

func TestMarginsIgnoreShortPagesAndCode(t *testing.T) {
	full := letter(bodyLines(72, 40)...)
	short := letter(bodyLines(72, 3)...)
	code := run(filler(14), leftEdge, 200, 10)
	code.Font = "Courier"
	code.Width = 520
	full.Runs = append(full.Runs, code)
	doc := analyze([]Page{full, full, short}, true)
	if bottom := doc.margins.bottom; bottom > 0.2*792 {
		t.Errorf("bottom = %v", bottom)
	}
	if right := doc.margins.right; right != 612-rightEdge {
		t.Errorf("right = %v, overflowing code must not count", right)
	}
}

func TestMarginsHaveLimits(t *testing.T) {
	doc := analyze([]Page{letter(run("sola", 500, 700, 12))}, true)
	if doc.margins.left > 0.25*612 || doc.margins.top > 0.2*792 {
		t.Errorf("margins = %+v", doc.margins)
	}
	if m := clampMargin(1, 100); m != 18 {
		t.Errorf("clampMargin min = %v", m)
	}
}

func TestChapterOnNewPageBreaksPage(t *testing.T) {
	title := run("Capitulo dos", leftEdge, 100, 20)
	doc := analyze([]Page{
		letter(bodyLines(72, 40)...),
		letter(bodyLines(72, 3)...),
		letter(concat([]Run{title}, bodyLines(140, 3))...),
	}, true)
	if p := findPara(t, doc, "Capitulo"); !p.pageBreak {
		t.Error("chapter after half a blank page has no page break")
	}
}

func TestReadableRuns(t *testing.T) {
	covered := run("tapado", 72, 100, 12)
	covered.Hidden = true
	page := letter(run("texto visible bastante largo", 72, 120, 12), covered)
	if got := page.readableRuns(); len(got) != 1 || got[0].Hidden {
		t.Errorf("covered text kept: %+v", got)
	}
	ocr := letter(covered)
	if got := ocr.readableRuns(); len(got) != 1 {
		t.Errorf("OCR layer lost: %+v", got)
	}
}

func TestDominantPageSize(t *testing.T) {
	a4 := Page{Width: 595, Height: 842}
	if w, h := dominantPageSize([]Page{a4, a4, {Width: 612, Height: 792}}); w != 595 || h != 842 {
		t.Errorf("size = %v x %v", w, h)
	}
}

func TestFooterWithPageNumber(t *testing.T) {
	var pages []Page
	for i := range 3 {
		pages = append(pages, letter(concat(bodyLines(100+float64(i), 3), []Run{
			run("Empresa S.A.", leftEdge, 750, 10), run(fmt.Sprint(i+1), 535, 750, 10),
		})...))
	}
	parts := docxParts(t, pages...)
	if !contains(parts["word/footer1.xml"], "PAGE") {
		t.Errorf("footer = %s", parts["word/footer1.xml"])
	}
}
