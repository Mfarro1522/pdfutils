package pdfoffice

import (
	"strings"
	"testing"
)

func TestFragmentsJoinRunsAndSplitAtGaps(t *testing.T) {
	a := run("Hola", 72, 100, 12)
	b := run("mundo", a.X+a.Width+2, 100, 12)
	far := run("lejos", 400, 100, 12)
	frags, rotated := buildFragments([]Run{a, b, far}, columnGapEm)
	if len(rotated) != 0 || len(frags) != 2 {
		t.Fatalf("frags = %+v", frags)
	}
	if frags[0].text() != "Hola mundo" || frags[1].text() != "lejos" {
		t.Errorf("texts %q %q", frags[0].text(), frags[1].text())
	}
}

func TestSuperscriptStaysInLine(t *testing.T) {
	a := run("mc", 72, 100, 12)
	sup := run("2", a.X+a.Width, 96, 8)
	frags, _ := buildFragments([]Run{a, sup}, columnGapEm)
	if len(frags) != 1 {
		t.Fatalf("frags = %+v", frags)
	}
	found := false
	for _, s := range frags[0].spans {
		found = found || (s.text == "2" && s.vert == "superscript")
	}
	if !found {
		t.Errorf("spans = %+v", frags[0].spans)
	}
}

func TestOverprintIsDropped(t *testing.T) {
	a := run("Negrita", 72, 100, 12)
	frags, _ := buildFragments([]Run{a, a}, columnGapEm)
	if len(frags) != 1 || frags[0].text() != "Negrita" {
		t.Fatalf("frags = %+v", frags)
	}
}

func TestRotatedTextGoesApart(t *testing.T) {
	r := run("vertical", 30, 400, 12)
	r.Angle = -90
	frags, rotated := buildFragments([]Run{r}, columnGapEm)
	if len(frags) != 0 || len(rotated) != 1 {
		t.Fatalf("frags %+v rotated %+v", frags, rotated)
	}
}

func TestAlignedCutsSplitNarrowColumns(t *testing.T) {
	row := func(y float64) []Run {
		return []Run{run("uno", 72, y, 10), run("dos", 92, y, 10), run("tres", 112, y, 10)}
	}
	cuts := alignedCuts([][]Run{row(100), row(112), row(124)})
	if len(cuts) != 3 || !cuts[0][1] || !cuts[0][2] {
		t.Fatalf("cuts = %v", cuts)
	}
	if few := alignedCuts([][]Run{row(100), row(112)}); len(few) == 2 && few[0][1] {
		t.Errorf("two rows are no column: %v", few)
	}
}

func TestTextAcrossBreaksTheColumn(t *testing.T) {
	row := func(y float64) []Run { return []Run{run("uno", 72, y, 10), run("dos", 92, y, 10)} }
	across := run("una linea larga cruza toda la columna", 72, 124, 10)
	cuts := alignedCuts([][]Run{row(100), row(112), {across}, row(136), row(148)})
	if cuts[0][1] {
		t.Errorf("column runs across a line of text: %v", cuts)
	}
}

func TestTwoColumnsReadDownEachOne(t *testing.T) {
	var runs []Run
	for i := range 10 {
		y := 100 + float64(i)*pitch
		left, right := run(filler(3)+" izq", 72, y, bodySize), run(filler(3)+" der", 320, y, bodySize)
		left.Width, right.Width = 216, 216
		runs = append(runs, left, right)
	}
	doc := analyze([]Page{letter(runs...)}, true)
	// With no period, the first column carries on into the second one.
	text := strings.Join(allText(doc), " ")
	if strings.LastIndex(text, "izq") > strings.Index(text, "der") {
		t.Errorf("columns mixed up: %q", text)
	}
}

func TestTableIsNotSplitInColumns(t *testing.T) {
	var runs []Run
	for i := range 6 {
		y := 100 + float64(i)*pitch
		runs = append(runs, run("nombre", 72, y, bodySize), run("12", 300, y, bodySize))
	}
	doc := analyze([]Page{letter(runs...)}, true)
	paras := textParas(doc)
	if len(paras) != 6 || !paras[0].first().isRow() {
		t.Fatalf("got %q", allText(doc))
	}
}
