package pdfoffice

import (
	"strings"
	"testing"
)

func TestWrappedLinesMakeOneParagraph(t *testing.T) {
	doc := analyze([]Page{letter(bodyLines(100, 4)...)}, true)
	if got := len(textParas(doc)); got != 1 {
		t.Fatalf("paragraphs = %d: %q", got, allText(doc))
	}
}

func TestHyphenationIsUndone(t *testing.T) {
	doc := analyze([]Page{letter(
		fullLine(filler(8)+" conver-", 100),
		fullLine("sion "+filler(8), 100+pitch),
		fullLine(filler(9)+".", 100+2*pitch),
	)}, true)
	if text := paraText(textParas(doc)[0]); !strings.Contains(text, "conversion") {
		t.Errorf("hyphen kept: %q", text)
	}
}

func TestFirstLineIndentStartsParagraph(t *testing.T) {
	runs := concat(bodyLines(100, 3), []Run{
		fullFrom(filler(8), leftEdge+18, 100+3*pitch),
		fullLine(filler(9), 100+4*pitch),
		fullLine(filler(4)+".", 100+5*pitch),
	})
	runs[len(runs)-1].Width = 200
	doc := analyze([]Page{letter(runs...)}, true)
	if got := len(textParas(doc)); got != 2 {
		t.Fatalf("paragraphs = %d: %q", got, allText(doc))
	}
}

func TestOneLineParagraphThenIndentedFirstLine(t *testing.T) {
	doc := analyze([]Page{letter(
		fullLine(filler(9)+".", 100),
		fullLine(filler(9), 100+pitch),
		fullFrom(filler(8), leftEdge+18, 100+2*pitch),
		fullLine(filler(9)+".", 100+3*pitch),
	)}, true)
	if got := len(textParas(doc)); got < 2 {
		t.Fatalf("paragraphs = %d: %q", got, allText(doc))
	}
}

func TestBulletsAndHanging(t *testing.T) {
	doc := analyze([]Page{letter(
		fullFrom("• "+filler(8), 90, 100),
		fullFrom(filler(8), 100, 100+pitch),
		run("• corta", 90, 100+2*pitch, bodySize),
		run("– sub", 110, 100+3*pitch, bodySize),
		run("• otra", 90, 100+4*pitch, bodySize),
	)}, true)
	paras := textParas(doc)
	if len(paras) != 4 {
		t.Fatalf("paragraphs = %d: %q", len(paras), allText(doc))
	}
	if paras[0].list != labelBullet || paras[0].textLeft != 100 {
		t.Errorf("first item: list %v textLeft %v", paras[0].list, paras[0].textLeft)
	}
	if paras[1].textLeft != 100 {
		t.Errorf("one-line item must share the indent, textLeft = %v", paras[1].textLeft)
	}
	if paras[2].level != 1 || paras[3].level != 0 {
		t.Errorf("levels = %d, %d", paras[2].level, paras[3].level)
	}
}

func TestNumberLabel(t *testing.T) {
	for _, token := range []string{"1.", "12)", "(3)", "a)", "B.", "ii.", "iv)", "IX.", "XII.", "xl)"} {
		if !numberLabel.MatchString(token) {
			t.Errorf("%q should be a label", token)
		}
	}
	// "ICC)" is a regression: letters of Roman numerals, but no numeral.
	for _, token := range []string{"ICC)", "civil.", "ill.", "mix.", "palabra.", "1234.", ".", "()"} {
		if numberLabel.MatchString(token) {
			t.Errorf("%q should not be a label", token)
		}
	}
}

func TestWrappedNumberIsNoListItem(t *testing.T) {
	doc := analyze([]Page{letter(
		fullLine(filler(8)+" Figure", 100),
		fullLine("1. "+filler(8), 100+pitch),
		fullLine(filler(9)+".", 100+2*pitch),
	)}, true)
	paras := textParas(doc)
	if len(paras) != 1 || paras[0].list != labelNone {
		t.Fatalf("got %q", allText(doc))
	}
}

func TestNumberAfterCompleteLineIsListItem(t *testing.T) {
	intro := run("Los pasos son:", leftEdge, 100, bodySize)
	doc := analyze([]Page{letter(
		intro,
		run("1. Primero", leftEdge, 100+pitch, bodySize),
		run("2. Segundo", leftEdge, 100+2*pitch, bodySize),
	)}, true)
	if p := findPara(t, doc, "1. Primero"); p.list != labelNumber {
		t.Errorf("list = %v", p.list)
	}
}

func TestHangingCaptionStaysWhole(t *testing.T) {
	doc := analyze([]Page{letter(
		fullLine("Figure 7: "+filler(8), 100),
		run("source files", leftEdge+50, 100+pitch, bodySize),
	)}, true)
	if got := len(textParas(doc)); got != 1 {
		t.Fatalf("caption split: %q", allText(doc))
	}
}

func TestHangingLineWrappedMidWordStays(t *testing.T) {
	doc := analyze([]Page{letter(
		fullLine("8.3 "+filler(8)+" Re-", 100),
		run("placement", leftEdge+36, 100+pitch, bodySize),
	)}, true)
	if got := len(textParas(doc)); got != 1 {
		t.Fatalf("split: %q", allText(doc))
	}
	if text := paraText(textParas(doc)[0]); !strings.HasSuffix(text, "Replacement") {
		t.Errorf("text = %q", text)
	}
}

func TestRightAlignNeedsLeftEdgeAwayFromColumn(t *testing.T) {
	// Two full lines with an indent are just text, not right-aligned.
	doc := analyze([]Page{letter(
		fullFrom(filler(8), leftEdge+18, 100),
		fullLine(filler(9), 100+pitch),
		fullLine(filler(9)+".", 100+2*pitch),
	)}, true)
	if p := textParas(doc)[0]; p.align == "right" {
		t.Errorf("align = %q", p.align)
	}
}

func TestCenteredLinesKeepTheirBreaks(t *testing.T) {
	center := func(text string, y float64) Run {
		r := run(text, 0, y, bodySize)
		r.X = 306 - r.Width/2
		return r
	}
	doc := analyze([]Page{letter(concat(
		[]Run{center("Ana Gomez", 100), center("Universidad de Lima", 100+pitch)},
		bodyLines(200, 3),
	)...)}, true)
	p := findPara(t, doc, "Ana")
	if p.align != "center" || !p.keepsBreaks() {
		t.Fatalf("align %q keeps %v", p.align, p.keepsBreaks())
	}
	if text := paraText(p); !strings.Contains(text, lineBreak) {
		t.Errorf("text = %q", text)
	}
}

func TestMonospacedLinesKeepTheirBreaks(t *testing.T) {
	code := func(text string, y float64) Run {
		r := run(text, leftEdge, y, 10)
		r.Font = "Courier"
		return r
	}
	doc := analyze([]Page{letter(concat(
		bodyLines(100, 4),
		[]Run{code("if ok {", 200), code("  run()", 212), code("}", 224)},
	)...)}, true)
	if p := findPara(t, doc, "if ok"); !p.keepsBreaks() {
		t.Errorf("code reflowed: %q", paraText(p))
	}
}

func TestSpacingNeedsThreeVotes(t *testing.T) {
	// One pair of lines is no evidence of the line spacing of a size.
	flow := []*pageFlow{newPageFlow(0, &Page{Width: 612, Height: 792, Runs: []Run{
		run("Autor", leftEdge, 100, bodySize), run("Fecha", leftEdge, 130, bodySize),
	}}, columnGapEm)}
	if st := collectStats(flow); len(st.pitches) != 0 {
		t.Errorf("pitches = %v", st.pitches)
	}
}

func TestHeadings(t *testing.T) {
	big := run("Titulo", leftEdge, 60, 24)
	num := run("1. Introduccion", leftEdge, 90, 16)
	bold := run("Seccion en negrita", leftEdge, 120, bodySize)
	bold.Font = "Times-Bold"
	doc := analyze([]Page{letter(concat([]Run{big, num, bold}, bodyLines(150, 5))...)}, true)
	if p := findPara(t, doc, "Titulo"); p.heading != 1 {
		t.Errorf("title level = %d", p.heading)
	}
	p := findPara(t, doc, "1. Introduccion")
	if p.heading != 2 || p.list != labelNone {
		t.Errorf("numbered heading: level %d list %v", p.heading, p.list)
	}
	if p := findPara(t, doc, "Seccion"); p.heading != 3 {
		t.Errorf("bold level = %d", p.heading)
	}
}

func TestContinuationAcrossPages(t *testing.T) {
	first := bodyLines(600, 3)
	first[2].Text = filler(9)
	doc := analyze([]Page{
		letter(first...),
		letter(run("sigue en minuscula.", leftEdge, 100, bodySize)),
	}, true)
	if got := len(textParas(doc)); got != 1 {
		t.Fatalf("not rejoined: %q", allText(doc))
	}
}

func TestContinuationSkipsFloatsButNotIntoThem(t *testing.T) {
	first := bodyLines(300, 3)
	first[2].Text = filler(9)
	img := Image{X: 150, Y: 100, Width: 300, Height: 200}
	floats := letter(fullLine("Figure 7: "+filler(8), 320))
	floats.Images = []Image{img}
	doc := analyze([]Page{
		letter(first...),
		floats,
		letter(bodyLines(300, 2)...),
	}, true)
	a := findPara(t, doc, "palabra")
	if len(a.lines) != 5 {
		t.Errorf("lines of the rejoined paragraph = %d: %q", len(a.lines), allText(doc))
	}
	if p := findPara(t, doc, "Figure 7"); len(p.lines) != 1 {
		t.Errorf("text merged into the caption: %q", paraText(p))
	}
}

func TestCodeIsNotContinued(t *testing.T) {
	first := bodyLines(600, 2)
	first[1].Text = filler(9)
	code := run("sigue()", leftEdge, 100, bodySize)
	code.Font = "Courier"
	doc := analyze([]Page{letter(first...), letter(code)}, true)
	if got := len(textParas(doc)); got != 2 {
		t.Fatalf("merged: %q", allText(doc))
	}
}

func TestFigureWaitsForTextBesideIt(t *testing.T) {
	code := func(text string, y float64) Run { return run(text, leftEdge, y, bodySize) }
	page := letter(code("uno", 120), code("dos", 134), code("tres", 148))
	page.Images = []Image{{X: 300, Y: 100, Width: 200, Height: 80}}
	doc := analyze([]Page{page}, true)
	if last := doc.paras[len(doc.paras)-1]; last.figure == nil {
		t.Fatalf("figure cuts the text: %q", allText(doc))
	}
}

func TestLineEnteringFigureBoxSlightly(t *testing.T) {
	l := &line{parts: []fragment{{x0: 72, x1: 310, size: 12}}}
	if overUnder(l, &Image{X: 300, Width: 200}) {
		t.Error("a line's tail inside the box stands beside the figure")
	}
	if !overUnder(&line{parts: []fragment{{x0: 200, x1: 500, size: 12}}}, &Image{X: 300, Width: 200}) {
		t.Error("a line across the figure does not stand beside it")
	}
}

func TestLabelFarFromItsTextMerges(t *testing.T) {
	for _, label := range []string{"•", "1."} {
		doc := analyze([]Page{letter(
			run(label, 90, 100, bodySize),
			run("texto del elemento", 200, 100, bodySize),
			run(label, 90, 100+pitch, bodySize),
			run("otro elemento", 200, 100+pitch, bodySize),
		)}, true)
		p := textParas(doc)[0]
		if p.list == labelNone || p.first().isRow() {
			t.Errorf("%s: taken for a table row: %q", label, allText(doc))
		}
	}
}
