package pdfoffice

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

const (
	nsW = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	nsR = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	nsA = "http://schemas.openxmlformats.org/drawingml/2006/main"
	nsP = "http://schemas.openxmlformats.org/presentationml/2006/main"

	nsWP  = "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"
	nsPic = "http://schemas.openxmlformats.org/drawingml/2006/picture"

	wmlContent = "application/vnd.openxmlformats-officedocument.wordprocessingml."
)

// docxWriter holds the state of one DOCX being written.
type docxWriter struct {
	doc    *document
	media  []mediaFile
	rels   []relationship
	nextID int
}

type mediaFile struct {
	name, path string
}

// writeDOCX writes the pages as a flowing, editable Word document.
func writeDOCX(w io.Writer, pages []Page) error {
	d := &docxWriter{doc: analyze(pages, true), nextID: 1}
	d.rels = []relationship{
		{"rId1", relStyles, "styles.xml"},
		{"rId2", relSettings, "settings.xml"},
		{"rId3", relNumbering, "numbering.xml"},
	}

	headerRef := d.addFurnitureRel(d.doc.header, relHeader, "header1.xml")
	footerRef := d.addFurnitureRel(d.doc.footer, relFooter, "footer1.xml")
	body := d.bodyXML(headerRef, footerRef)

	pkg := newOPCWriter(w)
	if err := d.writeParts(pkg, body); err != nil {
		return err
	}
	for _, m := range d.media {
		if err := pkg.mediaPart("word/media/"+m.name, m.path); err != nil {
			return err
		}
	}
	return pkg.close()
}

func (d *docxWriter) addFurnitureRel(lines []furnitureLine, kind, target string) string {
	if len(lines) == 0 {
		return ""
	}
	id := fmt.Sprintf("rId%d", len(d.rels)+1)
	d.rels = append(d.rels, relationship{id, kind, target})
	return id
}

func (d *docxWriter) writeParts(pkg *opcWriter, body string) error {
	overrides := []override{
		{"/word/document.xml", wmlContent + "document.main+xml"},
		{"/word/styles.xml", wmlContent + "styles+xml"},
		{"/word/settings.xml", wmlContent + "settings+xml"},
		{"/word/numbering.xml", wmlContent + "numbering+xml"},
	}
	if len(d.doc.header) > 0 {
		overrides = append(overrides, override{"/word/header1.xml", wmlContent + "header+xml"})
	}
	if len(d.doc.footer) > 0 {
		overrides = append(overrides, override{"/word/footer1.xml", wmlContent + "footer+xml"})
	}
	parts := []xmlPartData{
		{"[Content_Types].xml", contentTypesXML(overrides)},
		{"_rels/.rels", relsXML([]relationship{{"rId1", relOfficeDocument, "word/document.xml"}})},
		{"word/document.xml", body},
		{"word/_rels/document.xml.rels", relsXML(d.rels)},
		{"word/styles.xml", stylesXML(d.doc.stats)},
		{"word/settings.xml", settingsXML},
		{"word/numbering.xml", numberingXML},
	}
	if len(d.doc.header) > 0 {
		parts = append(parts, xmlPartData{"word/header1.xml", d.furnitureXML("hdr", d.doc.header)})
	}
	if len(d.doc.footer) > 0 {
		parts = append(parts, xmlPartData{"word/footer1.xml", d.furnitureXML("ftr", d.doc.footer)})
	}
	return pkg.xmlParts(parts)
}

func (d *docxWriter) bodyXML(headerRef, footerRef string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<w:document xmlns:w="%s" xmlns:r="%s" xmlns:wp="%s" xmlns:a="%s" xmlns:pic="%s"><w:body>`,
		nsW, nsR, nsWP, nsA, nsPic)
	for _, p := range d.doc.paras {
		if p.figure != nil {
			b.WriteString(d.figureXML(p))
		} else {
			b.WriteString(d.paragraphXML(p))
		}
	}
	b.WriteString(d.sectionXML(headerRef, footerRef))
	b.WriteString(`</w:body></w:document>`)
	return b.String()
}

func (d *docxWriter) sectionXML(headerRef, footerRef string) string {
	var b strings.Builder
	b.WriteString(`<w:sectPr>`)
	if headerRef != "" {
		fmt.Fprintf(&b, `<w:headerReference w:type="default" r:id="%s"/>`, headerRef)
	}
	if footerRef != "" {
		fmt.Fprintf(&b, `<w:footerReference w:type="default" r:id="%s"/>`, footerRef)
	}
	w, h := d.doc.width, d.doc.height
	orient := ""
	if w > h {
		orient = ` w:orient="landscape"`
	}
	fmt.Fprintf(&b, `<w:pgSz w:w="%d" w:h="%d"%s/>`, twips(w), twips(h), orient)
	m := d.doc.margins
	fmt.Fprintf(&b, `<w:pgMar w:top="%d" w:right="%d" w:bottom="%d" w:left="%d" w:header="%d" w:footer="%d" w:gutter="0"/>`,
		twips(m.top), twips(m.right), twips(m.bottom), twips(m.left), twips(d.headerDistance()), twips(d.footerDistance()))
	if d.doc.firstNumber != 1 {
		fmt.Fprintf(&b, `<w:pgNumType w:start="%d"/>`, d.doc.firstNumber)
	}
	if d.doc.titlePage {
		b.WriteString(`<w:titlePg/>`)
	}
	b.WriteString(`</w:sectPr>`)
	return b.String()
}

// The distance from the page edge to a header or footer, as in the PDF.
const (
	defaultFurnitureDistance  = 36.0
	smallestFurnitureDistance = 18.0
)

func (d *docxWriter) headerDistance() float64 {
	if len(d.doc.header) == 0 {
		return defaultFurnitureDistance
	}
	l := d.doc.header[0].line
	return math.Max(l.y()-ascentEm*l.size(), smallestFurnitureDistance)
}

func (d *docxWriter) footerDistance() float64 {
	if len(d.doc.footer) == 0 {
		return defaultFurnitureDistance
	}
	l := d.doc.footer[len(d.doc.footer)-1].line
	return math.Max(d.doc.height-l.y()-descentEm*l.size(), smallestFurnitureDistance)
}

func (d *docxWriter) paragraphXML(p *para) string {
	var b strings.Builder
	b.WriteString(`<w:p>`)
	b.WriteString(paragraphProperties(p))
	if p.first().isRow() {
		for i, part := range p.first().parts {
			if i > 0 {
				b.WriteString(`<w:r><w:tab/></w:r>`)
			}
			d.writeRuns(&b, part.spans)
		}
	} else {
		d.writeRuns(&b, p.spans())
	}
	b.WriteString(`</w:p>`)
	return b.String()
}

func paragraphProperties(p *para) string {
	var b strings.Builder
	b.WriteString(`<w:pPr>`)
	if p.heading > 0 {
		fmt.Fprintf(&b, `<w:pStyle w:val="Heading%d"/>`, p.heading)
	}
	if p.pageBreak {
		b.WriteString(`<w:pageBreakBefore/>`)
	}
	if p.list == labelBullet {
		fmt.Fprintf(&b, `<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="1"/></w:numPr>`, p.level)
	}
	first := p.first()
	if first.isRow() {
		b.WriteString(rowTabs(first.parts, first.colLeft, first.colRight))
	}
	b.WriteString(spacingXML(p))
	b.WriteString(indentXML(p))
	if p.align != "" {
		fmt.Fprintf(&b, `<w:jc w:val="%s"/>`, p.align)
	}
	b.WriteString(`</w:pPr>`)
	return b.String()
}

// rowTabs writes the tab stops of a row, relative to the left of its text.
// A last cell that ends at the right side gets a right tab: it stays there
// whatever its width, so a longer page number or a wider local font cannot
// push it to the next line.
func rowTabs(parts []fragment, left, right float64) string {
	var b strings.Builder
	b.WriteString(`<w:tabs>`)
	for i, part := range parts[1:] {
		if i == len(parts)-2 && math.Abs(part.x1-right) < 3 {
			fmt.Fprintf(&b, `<w:tab w:val="right" w:pos="%d"/>`, twips(right-left))
			continue
		}
		fmt.Fprintf(&b, `<w:tab w:val="left" w:pos="%d"/>`, twips(math.Max(part.x0-left, 0)))
	}
	b.WriteString(`</w:tabs>`)
	return b.String()
}

func spacingXML(p *para) string {
	var attrs []string
	if p.before >= 1 {
		attrs = append(attrs, fmt.Sprintf(`w:before="%d"`, twips(p.before)))
	}
	if pitch := p.pitch(); pitch > 0 {
		// "At least", unlike "exact", never clips the text if the user
		// picks a larger font later on.
		attrs = append(attrs, fmt.Sprintf(`w:line="%d" w:lineRule="atLeast"`, twips(pitch)))
	}
	if len(attrs) == 0 {
		return ""
	}
	return `<w:spacing ` + strings.Join(attrs, " ") + `/>`
}

func indentXML(p *para) string {
	first := p.first()
	if p.align == "center" || p.align == "right" {
		return ""
	}
	left := math.Max(p.textLeft-first.colLeft, 0)
	left = math.Min(left, 0.5*math.Max(first.colRight-first.colLeft, 0))
	firstLine := first.x0() - p.textLeft
	if first.isRow() {
		firstLine = 0
		left = math.Max(first.x0()-first.colLeft, 0)
	}

	var attrs []string
	if twips(left) > 0 {
		attrs = append(attrs, fmt.Sprintf(`w:left="%d"`, twips(left)))
	}
	switch {
	case twips(firstLine) > 0:
		attrs = append(attrs, fmt.Sprintf(`w:firstLine="%d"`, twips(firstLine)))
	case twips(-firstLine) > 0:
		hanging := math.Min(-firstLine, left)
		if twips(hanging) > 0 {
			attrs = append(attrs, fmt.Sprintf(`w:hanging="%d"`, twips(hanging)))
		}
	}
	if len(attrs) == 0 {
		return ""
	}
	return `<w:ind ` + strings.Join(attrs, " ") + `/>`
}

func (d *docxWriter) writeRuns(b *strings.Builder, spans []span) {
	for _, s := range spans {
		props := d.runProperties(s)
		for _, piece := range splitControls(s.text) {
			switch piece {
			case "\t":
				fmt.Fprintf(b, `<w:r>%s<w:tab/></w:r>`, props)
			case lineBreak:
				fmt.Fprintf(b, `<w:r>%s<w:br/></w:r>`, props)
			default:
				fmt.Fprintf(b, `<w:r>%s<w:t xml:space="preserve">%s</w:t></w:r>`, props, esc(piece))
			}
		}
	}
}

// splitControls cuts a text at its tabs and kept line breaks, which go
// apart in the output, and returns them as pieces of their own.
func splitControls(text string) []string {
	var out []string
	for text != "" {
		i := strings.IndexAny(text, "\t"+lineBreak)
		switch {
		case i < 0:
			return append(out, text)
		case i > 0:
			out = append(out, text[:i])
		}
		out = append(out, text[i:i+1])
		text = text[i+1:]
	}
	return out
}

// runProperties only states what differs from the document defaults,
// so the user can restyle the body text in one place.
func (d *docxWriter) runProperties(s span) string {
	var b strings.Builder
	if s.family != "" && s.family != d.doc.stats.family {
		f := esc(s.family)
		fmt.Fprintf(&b, `<w:rFonts w:ascii="%s" w:hAnsi="%s" w:eastAsia="%s" w:cs="%s"/>`, f, f, f, f)
	}
	if s.bold {
		b.WriteString(`<w:b/><w:bCs/>`)
	}
	if s.italic {
		b.WriteString(`<w:i/><w:iCs/>`)
	}
	if readableOnWhite(s.color) {
		fmt.Fprintf(&b, `<w:color w:val="%s"/>`, esc(s.color))
	}
	if halfPoints(s.size) != halfPoints(d.doc.stats.bodySize) {
		fmt.Fprintf(&b, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, halfPoints(s.size), halfPoints(s.size))
	}
	if s.vert != "" {
		fmt.Fprintf(&b, `<w:vertAlign w:val="%s"/>`, s.vert)
	}
	if b.Len() == 0 {
		return ""
	}
	return `<w:rPr>` + b.String() + `</w:rPr>`
}

// readableOnWhite tells whether a text color can stay in Word, where the
// dark page or shape behind the text is gone: white text would vanish. The
// limit is a contrast of 2:1 with white, in WCAG relative luminance.
func readableOnWhite(color string) bool {
	if len(color) != 6 {
		return false
	}
	rgb, err := strconv.ParseUint(color, 16, 32)
	if err != nil {
		return false
	}
	linear := func(shift uint) float64 {
		c := float64((rgb>>shift)&0xFF) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	luminance := 0.2126*linear(16) + 0.7152*linear(8) + 0.0722*linear(0)
	return 1.05/(luminance+0.05) >= 2
}

func halfPoints(size float64) int {
	return max(int(math.Round(size*2)), 2)
}

// figureXML places a picture inline, sized to fit the text area.
func (d *docxWriter) figureXML(p *para) string {
	img := p.figure
	m := d.doc.margins
	maxW := math.Max(d.doc.width-m.left-m.right, 36)
	maxH := math.Max(d.doc.height-m.top-m.bottom, 36)
	scale := math.Min(1, math.Min(maxW/img.Width, maxH/img.Height))
	cx, cy := emu(img.Width*scale), emu(img.Height*scale)

	n := d.nextID
	d.nextID++
	name := mediaName(img.file, n)
	d.media = append(d.media, mediaFile{name, img.file})
	rel := fmt.Sprintf("rId%d", len(d.rels)+1)
	d.rels = append(d.rels, relationship{rel, relImage, "media/" + name})

	var b strings.Builder
	b.WriteString(`<w:p><w:pPr>`)
	if p.pageBreak {
		b.WriteString(`<w:pageBreakBefore/>`)
	}
	if p.before >= 1 {
		fmt.Fprintf(&b, `<w:spacing w:before="%d"/>`, twips(p.before))
	}
	pageCenter := d.doc.width / 2
	if math.Abs(img.X+img.Width/2-pageCenter) < 0.05*d.doc.width {
		b.WriteString(`<w:jc w:val="center"/>`)
	}
	b.WriteString(`</w:pPr><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0">`)
	fmt.Fprintf(&b, `<wp:extent cx="%d" cy="%d"/><wp:docPr id="%d" name="Picture %d"/>`, cx, cy, n, n)
	b.WriteString(`<wp:cNvGraphicFramePr><a:graphicFrameLocks noChangeAspect="1"/></wp:cNvGraphicFramePr>`)
	fmt.Fprintf(&b, `<a:graphic><a:graphicData uri="%s"><pic:pic><pic:nvPicPr>`, nsPic)
	fmt.Fprintf(&b, `<pic:cNvPr id="%d" name="Picture %d"/><pic:cNvPicPr/></pic:nvPicPr>`, n, n)
	fmt.Fprintf(&b, `<pic:blipFill><a:blip r:embed="%s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`, rel)
	fmt.Fprintf(&b, `<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm>`, cx, cy)
	b.WriteString(`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic>`)
	b.WriteString(`</wp:inline></w:drawing></w:r></w:p>`)
	return b.String()
}

// furnitureXML writes a header or footer part. Digit groups that change
// between pages become real PAGE fields, which keep counting correctly
// after the user edits the document.
func (d *docxWriter) furnitureXML(tag string, lines []furnitureLine) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<w:%s xmlns:w="%s" xmlns:r="%s">`, tag, nsW, nsR)
	left := d.doc.margins.left
	right := d.doc.width - d.doc.margins.right
	for _, fl := range lines {
		l := *fl.line
		l.colLeft, l.colRight = left, right
		b.WriteString(`<w:p><w:pPr>`)
		if l.isRow() {
			b.WriteString(rowTabs(l.parts, left, right))
		}
		if align := singleLineAlignment(&l); align != "" && !l.isRow() {
			fmt.Fprintf(&b, `<w:jc w:val="%s"/>`, align)
		}
		b.WriteString(`</w:pPr>`)
		for i, part := range l.parts {
			if i > 0 {
				b.WriteString(`<w:r><w:tab/></w:r>`)
			}
			d.writeFurniturePart(&b, part, fl.pageField[i])
		}
		b.WriteString(`</w:p>`)
	}
	fmt.Fprintf(&b, `</w:%s>`, tag)
	return b.String()
}

func (d *docxWriter) writeFurniturePart(b *strings.Builder, part fragment, fields []bool) {
	hasField := false
	for _, isPage := range fields {
		hasField = hasField || isPage
	}
	if !hasField {
		d.writeRuns(b, part.spans)
		return
	}
	// A page number breaks the run structure: one style is enough here.
	text := part.text()
	props := d.runProperties(part.spans[0])
	literal := func(s string) {
		if s != "" {
			fmt.Fprintf(b, `<w:r>%s<w:t xml:space="preserve">%s</w:t></w:r>`, props, esc(s))
		}
	}
	end := 0
	for i, loc := range digitGroups.FindAllStringIndex(text, -1) {
		if !fields[i] {
			continue
		}
		literal(text[end:loc[0]])
		fmt.Fprintf(b, `<w:r>%s<w:fldChar w:fldCharType="begin"/></w:r>`, props)
		fmt.Fprintf(b, `<w:r>%s<w:instrText xml:space="preserve"> PAGE </w:instrText></w:r>`, props)
		fmt.Fprintf(b, `<w:r>%s<w:fldChar w:fldCharType="separate"/></w:r>`, props)
		fmt.Fprintf(b, `<w:r>%s<w:t>%s</w:t></w:r>`, props, text[loc[0]:loc[1]])
		fmt.Fprintf(b, `<w:r>%s<w:fldChar w:fldCharType="end"/></w:r>`, props)
		end = loc[1]
	}
	literal(text[end:])
}

// stylesXML sets the body text as the document default. The headings
// add structure (outline, navigation pane) and no looks of their own:
// each run already carries what it had in the PDF.
func stylesXML(st stats) string {
	family := st.family
	if family == "" {
		family = "Arial"
	}
	size := halfPoints(st.bodySize)
	if st.bodySize == 0 {
		size = 22
	}
	f := esc(family)
	var b strings.Builder
	fmt.Fprintf(&b, `<w:styles xmlns:w="%s"><w:docDefaults><w:rPrDefault><w:rPr>`, nsW)
	fmt.Fprintf(&b, `<w:rFonts w:ascii="%s" w:hAnsi="%s" w:eastAsia="%s" w:cs="%s"/>`, f, f, f, f)
	fmt.Fprintf(&b, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, size, size)
	b.WriteString(`</w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="0" w:line="240" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>`)
	b.WriteString(`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/></w:style>`)
	for level := 1; level <= 3; level++ {
		fmt.Fprintf(&b, `<w:style w:type="paragraph" w:styleId="Heading%d"><w:name w:val="heading %d"/>`, level, level)
		b.WriteString(`<w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/>`)
		fmt.Fprintf(&b, `<w:outlineLvl w:val="%d"/></w:pPr></w:style>`, level-1)
	}
	b.WriteString(`</w:styles>`)
	return b.String()
}

var settingsXML = fmt.Sprintf(`<w:settings xmlns:w="%s"><w:compat>`+
	`<w:compatSetting w:name="compatibilityMode" w:uri="http://schemas.microsoft.com/office/word" w:val="15"/>`+
	`</w:compat></w:settings>`, nsW)

var numberingXML = fmt.Sprintf(`<w:numbering xmlns:w="%s"><w:abstractNum w:abstractNumId="0">`+
	`<w:multiLevelType w:val="hybridMultilevel"/>%s%s%s</w:abstractNum>`+
	`<w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num></w:numbering>`,
	nsW, bulletLevel(0, "•", 360), bulletLevel(1, "◦", 720), bulletLevel(2, "▪", 1080))

// The Arial run font keeps Word from drawing the glyph with a symbol
// font, where these code points show up as squares.
func bulletLevel(level int, glyph string, left int) string {
	return fmt.Sprintf(`<w:lvl w:ilvl="%d"><w:start w:val="1"/><w:numFmt w:val="bullet"/>`+
		`<w:lvlText w:val="%s"/><w:lvlJc w:val="left"/>`+
		`<w:pPr><w:ind w:left="%d" w:hanging="360"/></w:pPr>`+
		`<w:rPr><w:rFonts w:ascii="Arial" w:hAnsi="Arial" w:cs="Arial" w:hint="default"/></w:rPr></w:lvl>`,
		level, glyph, left)
}
