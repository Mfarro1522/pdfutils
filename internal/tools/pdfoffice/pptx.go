package pdfoffice

import (
	"fmt"
	"io"
	"math"
	"strings"
)

const (
	pmlContent = "application/vnd.openxmlformats-officedocument.presentationml."
	// PowerPoint's limits for the slide size, in EMU: 1 and 56 inches.
	minSlideEMU = 914400
	maxSlideEMU = 51206400
	// Where the first baseline falls inside a line, as a fraction of the
	// font size, in the fonts PDFs usually carry.
	boxAscentEm = 0.92
	// Natural line height of those fonts, as a fraction of the font size.
	naturalLineEm = 1.2
	// Soft-wrapped boxes get this extra width so the same font does not
	// wrap sooner than in the PDF because of rounding.
	wrapSlack = 1.03
)

// writePPTX writes one slide per page: the page's graphics as a locked
// background, its figures as pictures and its text as editable boxes
// exactly where they were.
func writePPTX(w io.Writer, pages []Page) error {
	doc := analyze(pages, false)
	paras := make([][]*para, len(pages))
	for _, p := range doc.paras {
		paras[p.page] = append(paras[p.page], p)
	}
	slideW, slideH := slideSize(doc.width, doc.height)

	pkg := newOPCWriter(w)
	if err := writePPTXFrame(pkg, len(pages), slideW, slideH); err != nil {
		return err
	}
	for i := range pages {
		s := newSlideBuilder(&pages[i], slideW, slideH)
		if err := s.write(pkg, i+1, paras[i]); err != nil {
			return err
		}
	}
	return pkg.close()
}

// slideSize keeps the page proportions within PowerPoint's limits.
func slideSize(width, height float64) (cx, cy int64) {
	cx, cy = emu(width), emu(height)
	if largest := max(cx, cy); largest > maxSlideEMU {
		scale := float64(maxSlideEMU) / float64(largest)
		cx, cy = int64(float64(cx)*scale), int64(float64(cy)*scale)
	}
	if smallest := min(cx, cy); smallest < minSlideEMU {
		scale := float64(minSlideEMU) / float64(smallest)
		cx, cy = int64(float64(cx)*scale), int64(float64(cy)*scale)
	}
	return min(cx, maxSlideEMU), min(cy, maxSlideEMU)
}

func writePPTXFrame(pkg *opcWriter, slides int, cx, cy int64) error {
	overrides := []override{
		{"/ppt/presentation.xml", pmlContent + "presentation.main+xml"},
		{"/ppt/slideMasters/slideMaster1.xml", pmlContent + "slideMaster+xml"},
		{"/ppt/slideLayouts/slideLayout1.xml", pmlContent + "slideLayout+xml"},
		{"/ppt/theme/theme1.xml", "application/vnd.openxmlformats-officedocument.theme+xml"},
	}
	presRels := []relationship{
		{"rId1", relSlideMaster, "slideMasters/slideMaster1.xml"},
		{"rId2", relTheme, "theme/theme1.xml"},
	}
	var slideIDs strings.Builder
	for i := 1; i <= slides; i++ {
		overrides = append(overrides, override{fmt.Sprintf("/ppt/slides/slide%d.xml", i), pmlContent + "slide+xml"})
		id := fmt.Sprintf("rId%d", i+2)
		presRels = append(presRels, relationship{id, relSlide, fmt.Sprintf("slides/slide%d.xml", i)})
		fmt.Fprintf(&slideIDs, `<p:sldId id="%d" r:id="%s"/>`, 255+i, id)
	}
	presentation := fmt.Sprintf(`<p:presentation xmlns:a="%s" xmlns:r="%s" xmlns:p="%s">`+
		`<p:sldMasterIdLst><p:sldMasterId id="2147483648" r:id="rId1"/></p:sldMasterIdLst>`+
		`<p:sldIdLst>%s</p:sldIdLst><p:sldSz cx="%d" cy="%d"/><p:notesSz cx="6858000" cy="9144000"/>`+
		`</p:presentation>`, nsA, nsR, nsP, slideIDs.String(), cx, cy)

	return pkg.xmlParts([]xmlPartData{
		{"[Content_Types].xml", contentTypesXML(overrides)},
		{"_rels/.rels", relsXML([]relationship{{"rId1", relOfficeDocument, "ppt/presentation.xml"}})},
		{"ppt/presentation.xml", presentation},
		{"ppt/_rels/presentation.xml.rels", relsXML(presRels)},
		{"ppt/slideMasters/slideMaster1.xml", slideMasterXML},
		{"ppt/slideMasters/_rels/slideMaster1.xml.rels", relsXML([]relationship{
			{"rId1", relSlideLayout, "../slideLayouts/slideLayout1.xml"},
			{"rId2", relTheme, "../theme/theme1.xml"},
		})},
		{"ppt/slideLayouts/slideLayout1.xml", slideLayoutXML},
		{"ppt/slideLayouts/_rels/slideLayout1.xml.rels", relsXML([]relationship{
			{"rId1", relSlideMaster, "../slideMasters/slideMaster1.xml"},
		})},
		{"ppt/theme/theme1.xml", themeXML},
	})
}

// slideBuilder holds the state of one slide being written.
type slideBuilder struct {
	page    *Page
	scale   float64
	offX    int64
	offY    int64
	exact   bool
	shapes  strings.Builder
	nextID  int
	rels    []relationship
	media   []mediaFile
	mediaID int
}

// newSlideBuilder fits a page in the slide. All slides of a PPTX share
// one size, so a page of a different shape is centered inside it.
func newSlideBuilder(page *Page, slideW, slideH int64) *slideBuilder {
	pageW, pageH := float64(emu(page.Width)), float64(emu(page.Height))
	scale := math.Min(float64(slideW)/pageW, float64(slideH)/pageH)
	offX := (float64(slideW) - pageW*scale) / 2
	offY := (float64(slideH) - pageH*scale) / 2
	return &slideBuilder{
		page:   page,
		scale:  scale,
		offX:   int64(offX),
		offY:   int64(offY),
		exact:  offX < 12700 && offY < 12700,
		nextID: 2,
		rels:   []relationship{{"rId1", relSlideLayout, "../slideLayouts/slideLayout1.xml"}},
	}
}

func (s *slideBuilder) x(points float64) int64   { return s.offX + s.length(points) }
func (s *slideBuilder) y(points float64) int64   { return s.offY + s.length(points) }
func (s *slideBuilder) length(p float64) int64   { return int64(float64(emu(p)) * s.scale) }
func (s *slideBuilder) points(p float64) float64 { return p * s.scale }

func (s *slideBuilder) shapeID() int {
	id := s.nextID
	s.nextID++
	return id
}

func (s *slideBuilder) addMedia(number int, path string) string {
	s.mediaID++
	name := fmt.Sprintf("slide%d-%s", number, mediaName(path, s.mediaID))
	s.media = append(s.media, mediaFile{name, path})
	id := fmt.Sprintf("rId%d", len(s.rels)+1)
	s.rels = append(s.rels, relationship{id, relImage, "../media/" + name})
	return id
}

func (s *slideBuilder) write(pkg *opcWriter, number int, paras []*para) error {
	background := s.backgroundXML(number)
	for i := range s.page.Images {
		img := &s.page.Images[i]
		s.pictureXML(number, img.file, img.X, img.Y, img.Width, img.Height)
	}
	for _, p := range paras {
		if p.figure != nil {
			continue
		}
		s.textXML(p)
	}

	content := fmt.Sprintf(`<p:sld xmlns:a="%s" xmlns:r="%s" xmlns:p="%s"><p:cSld>%s<p:spTree>%s%s</p:spTree></p:cSld>`+
		`<p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>`,
		nsA, nsR, nsP, background, groupHeader, s.shapes.String())
	if err := pkg.xmlPart(fmt.Sprintf("ppt/slides/slide%d.xml", number), content); err != nil {
		return err
	}
	if err := pkg.xmlPart(fmt.Sprintf("ppt/slides/_rels/slide%d.xml.rels", number), relsXML(s.rels)); err != nil {
		return err
	}
	for _, m := range s.media {
		if err := pkg.mediaPart("ppt/media/"+m.name, m.path); err != nil {
			return err
		}
	}
	return nil
}

// backgroundXML sets the page's graphics as the slide background, which
// cannot be selected by accident while editing the text on top. A page
// of a different shape cannot stretch to the slide: it goes as a picture.
func (s *slideBuilder) backgroundXML(number int) string {
	color := s.page.BackgroundColor
	if s.page.backgroundFile != "" {
		if !s.exact {
			s.pictureXML(number, s.page.backgroundFile, 0, 0, s.page.Width, s.page.Height)
		} else {
			rel := s.addMedia(number, s.page.backgroundFile)
			return fmt.Sprintf(`<p:bg><p:bgPr><a:blipFill dpi="0" rotWithShape="1"><a:blip r:embed="%s"/>`+
				`<a:srcRect/><a:stretch><a:fillRect/></a:stretch></a:blipFill><a:effectLst/></p:bgPr></p:bg>`, rel)
		}
	}
	if color == "" {
		return ""
	}
	return fmt.Sprintf(`<p:bg><p:bgPr><a:solidFill><a:srgbClr val="%s"/></a:solidFill><a:effectLst/></p:bgPr></p:bg>`, esc(color))
}

func (s *slideBuilder) pictureXML(number int, path string, x, y, w, h float64) {
	rel := s.addMedia(number, path)
	id := s.shapeID()
	fmt.Fprintf(&s.shapes, `<p:pic><p:nvPicPr><p:cNvPr id="%d" name="Picture %d"/>`+
		`<p:cNvPicPr><a:picLocks noChangeAspect="1"/></p:cNvPicPr><p:nvPr/></p:nvPicPr>`+
		`<p:blipFill><a:blip r:embed="%s"/><a:stretch><a:fillRect/></a:stretch></p:blipFill>`+
		`<p:spPr><a:xfrm><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></p:spPr></p:pic>`,
		id, id, rel, s.x(x), s.y(y), s.length(w), s.length(h))
}

// textXML writes a paragraph as one text box, and a row as one box per
// cell. The only text with no pixels that gets here is an OCR layer: its
// box covers the scanned text it transcribes.
func (s *slideBuilder) textXML(p *para) {
	fill := ""
	if p.hidden() {
		fill = s.page.BackgroundColor
		if fill == "" {
			fill = "FFFFFF"
		}
	}
	first := p.first()
	if first.isRow() {
		for i := range first.parts {
			s.fragmentBox(first.parts[i], fill)
		}
		return
	}
	if math.Abs(first.parts[0].angle) > maxHorizontalAngle {
		s.fragmentBox(first.parts[0], fill)
		return
	}
	s.paragraphBox(p, fill)
}

func (s *slideBuilder) fragmentBox(f fragment, fill string) {
	width := s.length(f.x1 - f.x0)
	height := s.length(naturalLineEm * f.size)
	top := f.y - boxAscentEm*f.size
	x, y := s.x(f.x0), s.y(top)
	rotation := ""
	if math.Abs(f.angle) > maxHorizontalAngle {
		x, y, rotation = s.rotatedBox(f)
	}
	body := `<a:p>` + s.runsXML(f.spans) + `</a:p>`
	s.textBox(x, y, width, height, rotation, "none", fill, body)
}

// rotatedBox positions a rotated box. DrawingML rotates a shape around
// its center, while the PDF gives the start of the rotated baseline.
func (s *slideBuilder) rotatedBox(f fragment) (x, y int64, rotation string) {
	w, h := f.x1-f.x0, naturalLineEm*f.size
	rad := f.angle * math.Pi / 180
	// The box center, relative to the baseline start, before rotating.
	dx, dy := w/2, h/2-boxAscentEm*f.size
	cx := f.x0 + dx*math.Cos(rad) - dy*math.Sin(rad)
	cy := f.y + dx*math.Sin(rad) + dy*math.Cos(rad)
	angle := math.Mod(f.angle+360, 360)
	return s.x(cx - w/2), s.y(cy - h/2), fmt.Sprintf(` rot="%d"`, int64(angle*60000))
}

func (s *slideBuilder) paragraphBox(p *para, fill string) {
	first := p.first()
	left, right := p.left(), p.right()
	if p.list != labelNone {
		right = math.Max(right, p.textLeft)
	}
	width := right - left

	spacing := 1.0
	if pitch := p.pitch(); pitch > 0 {
		spacing = pitch / (naturalLineEm * first.size())
	}
	top := first.y() - boxAscentEm*first.size()*math.Min(spacing, 1)
	lines := float64(len(p.lines))
	height := naturalLineEm * first.size() * lines
	if pitch := p.pitch(); pitch > 0 {
		height = pitch*(lines-1) + naturalLineEm*first.size()
	}

	wrap := "none"
	x := left
	boxWidth := width
	if len(p.lines) > 1 && !p.keepsBreaks() {
		wrap = "square"
		boxWidth = width*wrapSlack + 2
		slack := boxWidth - width
		switch p.align {
		case "center":
			x -= slack / 2
		case "right":
			x -= slack
		}
	}
	body := `<a:p>` + s.paragraphProps(p, left, spacing) + s.runsXML(p.spans()) + `</a:p>`
	s.textBox(s.x(x), s.y(top), s.length(boxWidth), s.length(height), "", wrap, fill, body)
}

func (s *slideBuilder) paragraphProps(p *para, left, spacing float64) string {
	var attrs strings.Builder
	switch p.align {
	case "center":
		attrs.WriteString(` algn="ctr"`)
	case "right":
		attrs.WriteString(` algn="r"`)
	case "both":
		attrs.WriteString(` algn="just"`)
	}
	first := p.first()
	indent := first.x0() - p.textLeft
	marL := p.textLeft - left
	if s.length(marL) > 0 {
		fmt.Fprintf(&attrs, ` marL="%d"`, s.length(marL))
	}
	if indent < 0 {
		fmt.Fprintf(&attrs, ` indent="-%d"`, s.length(-indent))
	} else if s.length(indent) > 0 {
		fmt.Fprintf(&attrs, ` indent="%d"`, s.length(indent))
	}

	var children strings.Builder
	if math.Abs(spacing-1) > 0.02 {
		pct := int(math.Round(math.Max(spacing, 0.5) * 100000))
		fmt.Fprintf(&children, `<a:lnSpc><a:spcPct val="%d"/></a:lnSpc>`, pct)
	}
	if p.list == labelBullet {
		fmt.Fprintf(&children, `<a:buFont typeface="Arial"/><a:buChar char="%s"/>`, esc(p.bullet))
	}
	if attrs.Len() == 0 && children.Len() == 0 {
		return ""
	}
	return `<a:pPr` + attrs.String() + `>` + children.String() + `</a:pPr>`
}

func (s *slideBuilder) runsXML(spans []span) string {
	var b strings.Builder
	for _, sp := range spans {
		props := s.runProperties(sp)
		for _, piece := range splitControls(strings.ReplaceAll(sp.text, "\t", " ")) {
			if piece == lineBreak {
				fmt.Fprintf(&b, `<a:br>%s</a:br>`, props)
				continue
			}
			fmt.Fprintf(&b, `<a:r>%s<a:t>%s</a:t></a:r>`, props, esc(piece))
		}
	}
	return b.String()
}

func (s *slideBuilder) runProperties(sp span) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<a:rPr sz="%d"`, max(int(math.Round(s.points(sp.size)*100)), 100))
	if sp.bold {
		b.WriteString(` b="1"`)
	}
	if sp.italic {
		b.WriteString(` i="1"`)
	}
	switch sp.vert {
	case "superscript":
		b.WriteString(` baseline="30000"`)
	case "subscript":
		b.WriteString(` baseline="-25000"`)
	}
	b.WriteString(`>`)
	if sp.color != "" {
		fmt.Fprintf(&b, `<a:solidFill><a:srgbClr val="%s"/></a:solidFill>`, esc(sp.color))
	}
	if sp.family != "" {
		f := esc(sp.family)
		fmt.Fprintf(&b, `<a:latin typeface="%s"/><a:cs typeface="%s"/>`, f, f)
	}
	b.WriteString(`</a:rPr>`)
	return b.String()
}

// textBox writes one text box. A box that does not wrap must not ask for
// autofit: LibreOffice then wraps it at its width anyway, which breaks a
// title as soon as the local font is slightly wider than the PDF's.
func (s *slideBuilder) textBox(x, y, cx, cy int64, rotation, wrap, fill, body string) {
	id := s.shapeID()
	fillXML := `<a:noFill/>`
	if fill != "" {
		fillXML = fmt.Sprintf(`<a:solidFill><a:srgbClr val="%s"/></a:solidFill>`, esc(fill))
	}
	autofit := `<a:spAutoFit/>`
	if wrap == "none" {
		autofit = `<a:noAutofit/>`
	}
	fmt.Fprintf(&s.shapes, `<p:sp><p:nvSpPr><p:cNvPr id="%d" name="TextBox %d"/><p:cNvSpPr txBox="1"/><p:nvPr/></p:nvSpPr>`+
		`<p:spPr><a:xfrm%s><a:off x="%d" y="%d"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>%s</p:spPr>`+
		`<p:txBody><a:bodyPr wrap="%s" lIns="0" tIns="0" rIns="0" bIns="0" rtlCol="0" anchor="t">%s</a:bodyPr>`+
		`<a:lstStyle/>%s</p:txBody></p:sp>`,
		id, id, rotation, x, y, cx, cy, fillXML, wrap, autofit, body)
}

const groupHeader = `<p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>` +
	`<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>`

var slideMasterXML = fmt.Sprintf(`<p:sldMaster xmlns:a="%s" xmlns:r="%s" xmlns:p="%s"><p:cSld>`+
	`<p:bg><p:bgRef idx="1001"><a:schemeClr val="bg1"/></p:bgRef></p:bg><p:spTree>%s</p:spTree></p:cSld>`+
	`<p:clrMap bg1="lt1" tx1="dk1" bg2="lt2" tx2="dk2" accent1="accent1" accent2="accent2" accent3="accent3" `+
	`accent4="accent4" accent5="accent5" accent6="accent6" hlink="hlink" folHlink="folHlink"/>`+
	`<p:sldLayoutIdLst><p:sldLayoutId id="2147483649" r:id="rId1"/></p:sldLayoutIdLst></p:sldMaster>`,
	nsA, nsR, nsP, groupHeader)

var slideLayoutXML = fmt.Sprintf(`<p:sldLayout xmlns:a="%s" xmlns:r="%s" xmlns:p="%s" type="blank" preserve="1">`+
	`<p:cSld name="Blank"><p:spTree>%s</p:spTree></p:cSld>`+
	`<p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sldLayout>`,
	nsA, nsR, nsP, groupHeader)

// themeXML is the smallest complete theme: PowerPoint refuses a
// presentation without one, and every list here is mandatory.
var themeXML = fmt.Sprintf(`<a:theme xmlns:a="%s" name="Office"><a:themeElements>`+
	`<a:clrScheme name="Office">`+
	`<a:dk1><a:srgbClr val="000000"/></a:dk1><a:lt1><a:srgbClr val="FFFFFF"/></a:lt1>`+
	`<a:dk2><a:srgbClr val="44546A"/></a:dk2><a:lt2><a:srgbClr val="E7E6E6"/></a:lt2>`+
	`<a:accent1><a:srgbClr val="4472C4"/></a:accent1><a:accent2><a:srgbClr val="ED7D31"/></a:accent2>`+
	`<a:accent3><a:srgbClr val="A5A5A5"/></a:accent3><a:accent4><a:srgbClr val="FFC000"/></a:accent4>`+
	`<a:accent5><a:srgbClr val="5B9BD5"/></a:accent5><a:accent6><a:srgbClr val="70AD47"/></a:accent6>`+
	`<a:hlink><a:srgbClr val="0563C1"/></a:hlink><a:folHlink><a:srgbClr val="954F72"/></a:folHlink>`+
	`</a:clrScheme>`+
	`<a:fontScheme name="Office">`+
	`<a:majorFont><a:latin typeface="Arial"/><a:ea typeface=""/><a:cs typeface=""/></a:majorFont>`+
	`<a:minorFont><a:latin typeface="Arial"/><a:ea typeface=""/><a:cs typeface=""/></a:minorFont>`+
	`</a:fontScheme>`+
	`<a:fmtScheme name="Office">`+
	`<a:fillStyleLst>%[2]s%[2]s%[2]s</a:fillStyleLst>`+
	`<a:lnStyleLst>%[3]s%[3]s%[3]s</a:lnStyleLst>`+
	`<a:effectStyleLst>%[4]s%[4]s%[4]s</a:effectStyleLst>`+
	`<a:bgFillStyleLst>%[2]s%[2]s%[2]s</a:bgFillStyleLst>`+
	`</a:fmtScheme></a:themeElements></a:theme>`,
	nsA,
	`<a:solidFill><a:schemeClr val="phClr"/></a:solidFill>`,
	`<a:ln w="6350"><a:solidFill><a:schemeClr val="phClr"/></a:solidFill></a:ln>`,
	`<a:effectStyle><a:effectLst/></a:effectStyle>`)
