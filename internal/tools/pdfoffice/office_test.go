package pdfoffice

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pdfutils/internal/spool"
	"pdfutils/internal/tools"
)

func contains(s, sub string) bool { return strings.Contains(s, sub) }

func TestDocxTextAndStyles(t *testing.T) {
	bold := run("negrita", leftEdge, 100, bodySize)
	bold.Font = "Arial-BoldMT"
	white := run("blanco", leftEdge, 120, bodySize)
	white.Color = "FFFFFF"
	red := run("rojo <&>", leftEdge, 140, bodySize)
	red.Color = "CC0000"
	body := parts0(t, letter(concat([]Run{bold, white, red}, bodyLines(180, 3))...))
	for _, want := range []string{"<w:b/>", `w:val="CC0000"`, "rojo &lt;&amp;&gt;"} {
		if !contains(body, want) {
			t.Errorf("no %q in %s", want, body)
		}
	}
	if contains(body, "FFFFFF") {
		t.Error("white text would be invisible on a white page")
	}
}

func parts0(t *testing.T, pages ...Page) string {
	t.Helper()
	return docxParts(t, pages...)["word/document.xml"]
}

func TestReadableOnWhite(t *testing.T) {
	for color, want := range map[string]bool{"000000": true, "CC0000": true, "FFFFFF": false, "FFFF66": false} {
		if got := readableOnWhite(color); got != want {
			t.Errorf("readableOnWhite(%q) = %v", color, got)
		}
	}
}

func TestSplitControls(t *testing.T) {
	got := splitControls("a\tb\nc")
	if strings.Join(got, "|") != "a|\t|b|\n|c" {
		t.Errorf("got %q", got)
	}
}

func TestDocxHeaderHasPageFieldAndRightTab(t *testing.T) {
	parts := docxParts(t, numbered(3, 1)...)
	header := parts["word/header1.xml"]
	if !contains(header, "PAGE") {
		t.Errorf("no PAGE field: %s", header)
	}
	if !contains(header, `w:val="right"`) {
		t.Errorf("page number without a right tab: %s", header)
	}
	if !contains(parts["word/document.xml"], "headerReference") {
		t.Error("no header reference")
	}
}

func TestDocxKeptBreaks(t *testing.T) {
	code := func(text string, y float64) Run {
		r := run(text, leftEdge, y, 10)
		r.Font = "Courier"
		return r
	}
	body := parts0(t, letter(concat(bodyLines(100, 3), []Run{code("a()", 200), code("b()", 212)})...))
	if !contains(body, "<w:br/>") {
		t.Errorf("no line break in %s", body)
	}
}

func TestDocxTableRowUsesTabs(t *testing.T) {
	var runs []Run
	for i := range 4 {
		y := 100 + float64(i)*pitch
		runs = append(runs, run("nombre", 72, y, bodySize), run("12", 300, y, bodySize))
	}
	if body := parts0(t, letter(runs...)); !contains(body, "<w:tab/>") {
		t.Errorf("no tabs: %s", body)
	}
}

func TestDocxFigureFromFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "fig.png")
	if err := os.WriteFile(file, pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	page := letter(bodyLines(100, 3)...)
	page.Images = []Image{{X: 100, Y: 200, Width: 200, Height: 100, file: file}}
	parts := docxParts(t, page)
	if _, ok := parts["word/media/image1.png"]; !ok {
		t.Fatalf("no media: %v", keys(parts))
	}
	if !contains(parts["word/document.xml"], "<w:drawing>") {
		t.Error("no drawing")
	}
	if !contains(parts["word/_rels/document.xml.rels"], "media/image1.png") {
		t.Error("no relationship")
	}
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestDocxMissingMediaFails(t *testing.T) {
	page := letter(bodyLines(100, 1)...)
	page.Images = []Image{{X: 100, Y: 200, Width: 200, Height: 100, file: "/nonexistent/x.png"}}
	if err := writeDOCX(&strings.Builder{}, []Page{page}); err == nil {
		t.Error("expected an error")
	}
}

func TestPptxOneSlidePerPage(t *testing.T) {
	parts := pptxParts(t, letter(run("uno", 72, 100, 12)), letter(run("dos", 72, 100, 12)))
	for _, name := range []string{"ppt/slides/slide1.xml", "ppt/slides/slide2.xml", "ppt/presentation.xml", "ppt/theme/theme1.xml"} {
		if _, ok := parts[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
	if !contains(parts["ppt/slides/slide2.xml"], "dos") {
		t.Error("text out of its slide")
	}
}

// LibreOffice wraps a box with wrap="none" and spAutoFit at the box width;
// that broke lines the PDF did not break.
func TestPptxSingleLinesNeverWrap(t *testing.T) {
	slide := pptxParts(t, letter(run("una sola linea", 72, 100, 12)))["ppt/slides/slide1.xml"]
	if !contains(slide, `wrap="none"`) || !contains(slide, "<a:noAutofit/>") {
		t.Errorf("slide = %s", slide)
	}
	if contains(slide, "spAutoFit") {
		t.Error("spAutoFit with wrap none")
	}
}

func TestPptxParagraphsWrap(t *testing.T) {
	slide := pptxParts(t, letter(bodyLines(100, 3)...))["ppt/slides/slide1.xml"]
	if !contains(slide, `wrap="square"`) || !contains(slide, "<a:spAutoFit/>") {
		t.Errorf("slide = %s", slide)
	}
}

func TestPptxHiddenLayerCoversTheScan(t *testing.T) {
	r := run("texto del escaneo", 72, 100, 12)
	r.Hidden = true
	slide := pptxParts(t, letter(r))["ppt/slides/slide1.xml"]
	if !contains(slide, "<a:solidFill><a:srgbClr val=\"FFFFFF\"/></a:solidFill></p:spPr>") {
		t.Errorf("box without fill: %s", slide)
	}
}

func TestPptxRotationAndBreaks(t *testing.T) {
	r := run("girado", 100, 400, 12)
	r.Angle = -90
	center := func(text string, y float64) Run {
		c := run(text, 0, y, 12)
		c.X = 306 - c.Width/2
		return c
	}
	slide := pptxParts(t, letter(r, center("Ana Gomez", 100), center("Universidad de Lima", 100+pitch)))["ppt/slides/slide1.xml"]
	if !contains(slide, "rot=") {
		t.Errorf("no rotation: %s", slide)
	}
	if !contains(slide, "<a:br>") {
		t.Errorf("no kept break: %s", slide)
	}
}

func TestPptxBackgrounds(t *testing.T) {
	file := filepath.Join(t.TempDir(), "bg.png")
	if err := os.WriteFile(file, pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	color := letter(run("a", 72, 100, 12))
	color.BackgroundColor = "112233"
	picture := letter(run("b", 72, 100, 12))
	picture.backgroundFile = file
	parts := pptxParts(t, color, picture)
	if !contains(parts["ppt/slides/slide1.xml"], `val="112233"`) {
		t.Error("no background color")
	}
	if !contains(parts["ppt/slides/_rels/slide2.xml.rels"], "media/") {
		t.Error("no background picture")
	}
}

func TestSlideSizeStaysInPowerPointLimits(t *testing.T) {
	cx, cy := slideSize(612, 792)
	if cx != emu(612) || cy != emu(792) {
		t.Errorf("letter = %d x %d", cx, cy)
	}
	const maxEMU = 51206400
	if cx, cy := slideSize(5000, 3000); cx > maxEMU || cy > maxEMU {
		t.Errorf("poster = %d x %d", cx, cy)
	}
	if cx, cy := slideSize(100, 100); cx < 914400 || cy < 914400 {
		t.Errorf("tiny = %d x %d", cx, cy)
	}
}

func TestPptxMixedPageSizesFit(t *testing.T) {
	parts := pptxParts(t, letter(run("a", 72, 100, 12)), letter(run("b", 72, 100, 12)),
		Page{Width: 1000, Height: 500, Runs: []Run{run("c", 900, 400, 12)}})
	if len(parts) == 0 {
		t.Fatal("empty")
	}
}

// Tool: the job's life and the rules on output files.

func newJob(t *testing.T) (*Tool, string, string) {
	t.Helper()
	store := spool.NewStore()
	t.Cleanup(store.Close)
	job, err := store.Begin()
	if err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(t.TempDir(), "doc.pdf")
	if err := os.WriteFile(input, []byte("%PDF"), 0o600); err != nil {
		t.Fatal(err)
	}
	return New(store), job, input
}

func request(input, job, format string) tools.Request {
	return tools.Request{Inputs: []string{input}, Suffix: "conv", Options: map[string]any{"job": job, "format": format}}
}

func TestToolIdentity(t *testing.T) {
	tool := New(spool.NewStore())
	if tool.ID() != "pdfoffice" || !tool.Available() {
		t.Error("identity")
	}
}

func TestToolWritesBothFormats(t *testing.T) {
	for _, format := range []string{FormatDOCX, FormatPPTX} {
		tool, job, input := newJob(t)
		page := letter(bodyLines(100, 3)...)
		page.Images = []Image{{X: 100, Y: 200, Width: 50, Height: 50, Data: pngBytes(t)}}
		page.Background = pngBytes(t)
		if err := tool.AddPage(context.Background(), job, 1, page); err != nil {
			t.Fatal(err)
		}
		if err := tool.AddPage(context.Background(), job, 2, letter()); err != nil {
			t.Fatal(err)
		}
		res, err := tool.Run(context.Background(), request(input, job, format))
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(filepath.Dir(input), "doc_conv."+format); res.Outputs[0] != want {
			t.Errorf("output = %s", res.Outputs[0])
		}
		if res.Info["pagesWithoutText"] != 1 {
			t.Errorf("info = %v", res.Info)
		}
		data, err := os.ReadFile(res.Outputs[0])
		if err != nil {
			t.Fatal(err)
		}
		unpack(t, data)
		if _, err := tool.jobs.Dir(job); err == nil {
			t.Error("the job outlived the run")
		}
	}
}

func TestToolNeverOverwrites(t *testing.T) {
	tool, job, input := newJob(t)
	existing := filepath.Join(filepath.Dir(input), "doc_conv.docx")
	if err := os.WriteFile(existing, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := tool.AddPage(context.Background(), job, 1, letter(run("a", 72, 100, 12))); err != nil {
		t.Fatal(err)
	}
	res, err := tool.Run(context.Background(), request(input, job, FormatDOCX))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(res.Outputs[0], "doc_conv (2).docx") {
		t.Errorf("output = %s", res.Outputs[0])
	}
	if got, _ := os.ReadFile(existing); string(got) != "mine" {
		t.Error("overwrote the user's file")
	}
}

func TestToolErrors(t *testing.T) {
	tool, job, input := newJob(t)
	if _, err := tool.Run(context.Background(), request(input, "nope", FormatDOCX)); err == nil {
		t.Error("bad job")
	}
	if _, err := tool.Run(context.Background(), request(input, job, "odt")); err == nil {
		t.Error("bad format")
	}

	tool, job, input = newJob(t)
	if _, err := tool.Run(context.Background(), request(input, job, FormatDOCX)); err == nil {
		t.Error("no pages")
	}

	tool, job, _ = newJob(t)
	if err := tool.AddPage(context.Background(), "nope", 1, letter()); err == nil {
		t.Error("add to a bad job")
	}
	if err := tool.AddPage(context.Background(), job, 0, letter()); err == nil {
		t.Error("index 0")
	}
	if err := tool.AddPage(context.Background(), job, 1, Page{}); err == nil {
		t.Error("page without size")
	}
	bad := letter()
	bad.Images = []Image{{Width: 1, Height: 1, Data: []byte("<svg>")}}
	if err := tool.AddPage(context.Background(), job, 1, bad); err == nil {
		t.Error("an image that is neither PNG nor JPEG")
	}
	bad = letter()
	bad.Background = []byte("nope")
	if err := tool.AddPage(context.Background(), job, 1, bad); err == nil {
		t.Error("a bad background")
	}
}

func TestToolSkipsEmptyImages(t *testing.T) {
	tool, job, _ := newJob(t)
	page := letter()
	page.Images = []Image{{Width: 0, Height: 10}}
	if err := tool.AddPage(context.Background(), job, 1, page); err != nil {
		t.Error(err)
	}
}

func TestToolRemovesOutputOnFailure(t *testing.T) {
	tool, job, input := newJob(t)
	page := letter(run("a", 72, 100, 12))
	page.Images = []Image{{X: 1, Y: 1, Width: 50, Height: 50, Data: pngBytes(t)}}
	if err := tool.AddPage(context.Background(), job, 1, page); err != nil {
		t.Fatal(err)
	}
	dir, err := tool.jobs.Dir(job)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "page-000001-img0.png")); err != nil {
		t.Fatal(err)
	}
	if _, err := tool.Run(context.Background(), request(input, job, FormatDOCX)); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(input), "doc_conv.docx")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("partial output left behind: %v", err)
	}
}
