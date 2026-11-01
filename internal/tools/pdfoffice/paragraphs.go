package pdfoffice

import (
	"math"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type labelKind int

const (
	labelNone labelKind = iota
	labelBullet
	labelNumber
)

// How far the text is from the start of a label drawn in the same run as
// the text, as a fraction of the font size: "• " and "1. " in usual fonts.
const (
	bulletAdvanceEm = 0.65
	numberAdvanceEm = 1.25
	// The largest indent of the text of a list item from its label.
	maxHangingEm = 3.5
)

// line is the text of one baseline in reading order. More than one part
// means a row: cells separated by large gaps.
type line struct {
	parts             []fragment
	colLeft, colRight float64
	label             labelKind
	bullet            string
	// textX is where the text starts after a list label (0 if unknown).
	textX float64
}

func (l *line) x0() float64   { return l.parts[0].x0 }
func (l *line) x1() float64   { return l.parts[len(l.parts)-1].x1 }
func (l *line) y() float64    { return l.parts[0].y }
func (l *line) size() float64 { return l.parts[0].size }
func (l *line) isRow() bool   { return len(l.parts) > 1 }

func (l *line) text() string {
	parts := make([]string, len(l.parts))
	for i, p := range l.parts {
		parts[i] = p.text()
	}
	return strings.Join(parts, " ")
}

func (l *line) allBold() bool {
	for _, p := range l.parts {
		if !p.allBold() {
			return false
		}
	}
	return true
}

func (l *line) hidden() bool {
	for _, p := range l.parts {
		if !p.hidden {
			return false
		}
	}
	return true
}

// entry is one step of a page's reading order: a line or a figure.
type entry struct {
	line   *line
	figure *Image
	top    float64
}

// leafEntries turns a leaf into lines and figures, top to bottom.
func leafEntries(lf leaf) []entry {
	var frags []fragment
	var entries []entry
	for _, it := range lf.items {
		if it.figure != nil {
			entries = append(entries, entry{figure: it.figure, top: it.top})
		} else {
			frags = append(frags, *it.frag)
		}
	}
	sort.SliceStable(frags, func(i, j int) bool { return frags[i].y < frags[j].y })
	for i := 0; i < len(frags); {
		j := i + 1
		for j < len(frags) && frags[j].y-frags[i].y <= 0.5*math.Min(frags[i].size, frags[j].size) {
			j++
		}
		parts := append([]fragment(nil), frags[i:j]...)
		sort.SliceStable(parts, func(a, b int) bool { return parts[a].x0 < parts[b].x0 })
		l := &line{parts: parts, colLeft: lf.colLeft, colRight: lf.colRight}
		detectLabel(l)
		entries = append(entries, entry{line: l, top: frags[i].y - ascentEm*frags[i].size})
		i = j
	}
	sort.SliceStable(entries, func(a, b int) bool { return entries[a].top < entries[b].top })
	holdFiguresBesideText(entries)
	return entries
}

// holdFiguresBesideText moves each figure after the lines that stand next
// to it: by position alone, it would cut a paragraph in two.
func holdFiguresBesideText(entries []entry) {
	for i := len(entries) - 1; i >= 0; i-- {
		img := entries[i].figure
		if img == nil {
			continue
		}
		for j := i; j+1 < len(entries) && entries[j+1].line != nil; j++ {
			if entries[j+1].top >= img.Y+img.Height || overUnder(entries[j+1].line, img) {
				break
			}
			entries[j], entries[j+1] = entries[j+1], entries[j]
		}
	}
}

// overUnder tells whether a line runs across a figure, not next to it. The
// end of a line may well enter the figure's box without touching its ink.
func overUnder(l *line, img *Image) bool {
	const maxIntrusion = 0.2
	shared := math.Min(l.x1(), img.X+img.Width) - math.Max(l.x0(), img.X)
	return shared > maxIntrusion*(l.x1()-l.x0())
}

// numberLabel accepts numbers, single letters and well-formed Roman
// numerals up to 99: "ICC)" or "civil." end like a label but are just words.
var numberLabel = regexp.MustCompile(`^\(?(\d{1,3}|[a-zA-Z]|` +
	`(xc|xl|l?x{1,3}|l)(ix|iv|v?i{0,3})|ix|iv|vi{0,3}|i{1,3}|` +
	`(XC|XL|L?X{1,3}|L)(IX|IV|V?I{0,3})|IX|IV|VI{0,3}|I{1,3})[.)]$`)

// captionLabel recognizes the start of a caption: "Figure 3:", "Tabla 2.".
// "Figure 3 shows..." is a sentence that happens to start the same way.
var captionLabel = regexp.MustCompile(`(?i)^(fig(ure|ura)?|tab(le|la)|cuadro|gr[aá]fico|chart|imagen|image|` +
	`ilustraci[oó]n|esquema|diagrama?|mapa)\.?\s*\d+[a-z]?\s*[:.\-–—]`)

// maxCaptionHangingEm covers the width of a label like "Figure 12: ".
const maxCaptionHangingEm = 7.0

// Private-use code points of the Symbol and Wingdings bullets, as Word
// exports them, and the plain glyph each one stands for.
var bulletGlyphs = map[rune]string{
	'': "•", '': "▪", '': "▫", '': "➢", '': "✓", '': "❖",
	'•': "•", '‣': "‣", '◦': "◦", '⁃': "⁃", '∙': "•", '▪': "▪", '▫': "▫", '●': "●",
	'○': "○", '■': "■", '□': "□", '▸': "▸", '►': "►", '▶': "▶", '➢': "➢", '➤': "➤",
	'✓': "✓", '✔': "✔", '·': "•",
}

// detectLabel recognizes a list label at the start of a line. A label
// far from its text arrives as a part of its own; merging it keeps the
// list item from being mistaken for a table row.
func detectLabel(l *line) {
	first := &l.parts[0]
	text := first.text()

	if glyph, n := bulletOf(first, text); glyph != "" {
		// A bullet with nothing after it is just a stray glyph.
		if strings.TrimSpace(text[n:]) == "" && len(l.parts) == 1 {
			return
		}
		l.label, l.bullet = labelBullet, glyph
		if first.firstRun == text[:n] {
			l.textX = first.secondX
		}
		first.spans = trimSpans(dropPrefix(first.spans, n))
		if len(first.spans) == 0 {
			mergeLabelPart(l)
		}
		return
	}

	token, _, _ := strings.Cut(text, " ")
	if !numberLabel.MatchString(token) {
		return
	}
	l.label = labelNumber
	if first.firstRun == token {
		l.textX = first.secondX
	}
	if token == text && len(l.parts) > 1 {
		first.spans = appendSpan(first.spans, withText(first.spans[0], "\t"))
		mergeLabelPart(l)
	}
}

func withText(s span, text string) span {
	s.text = text
	return s
}

// bulletOf returns the bullet glyph at the start of a fragment and the
// bytes it takes, or "" when the fragment does not start with one.
func bulletOf(f *fragment, text string) (string, int) {
	r, size := utf8.DecodeRuneInString(text)
	rest := text[size:]
	spaced := rest == "" || strings.HasPrefix(rest, " ")

	if glyph, ok := bulletGlyphs[r]; ok {
		return glyph, size
	}
	if spaced && (r == '-' || r == '–' || r == '—' || r == '*') {
		return "–", size
	}
	family := strings.ToLower(f.spans[0].family)
	symbolic := strings.Contains(family, "wingdings") || strings.Contains(family, "symbol")
	if spaced && (symbolic && r == '§' || (r == 'o' && (symbolic || strings.Contains(family, "courier")))) {
		if r == '§' {
			return "▪", size
		}
		return "◦", size
	}
	return "", 0
}

func dropPrefix(spans []span, n int) []span {
	out := append([]span(nil), spans...)
	out[0].text = out[0].text[n:]
	return out
}

// mergeLabelPart joins the label part with the part that follows it.
func mergeLabelPart(l *line) {
	if len(l.parts) < 2 {
		return
	}
	first, next := l.parts[0], l.parts[1]
	merged := next
	merged.x0 = first.x0
	merged.spans = append(append([]span(nil), first.spans...), next.spans...)
	l.textX = next.x0
	l.parts = append([]fragment{merged}, l.parts[2:]...)
}

// para is a paragraph or a figure, in document order.
type para struct {
	lines  []*line
	figure *Image
	page   int
	// lastPage differs from page once a paragraph spans a page break.
	lastPage int

	list      labelKind
	bullet    string
	level     int
	heading   int
	align     string // "", "center", "right" or "both"
	textLeft  float64
	before    float64
	pageBreak bool
	// afterJump: it starts a new page or column, not just the next line.
	afterJump bool
}

func (p *para) first() *line { return p.lines[0] }
func (p *para) last() *line  { return p.lines[len(p.lines)-1] }

func (p *para) right() float64 {
	right := math.Inf(-1)
	for _, l := range p.lines {
		right = math.Max(right, l.x1())
	}
	return right
}

func (p *para) left() float64 {
	left := math.Inf(1)
	for _, l := range p.lines {
		left = math.Min(left, l.x0())
	}
	return left
}

// pitch is the typical distance between baselines; 0 with a single
// line. Jumps between pages or columns of a rejoined paragraph, which
// say nothing about its line spacing, are left out.
func (p *para) pitch() float64 {
	var deltas []float64
	for i := 1; i < len(p.lines); i++ {
		delta := p.lines[i].y() - p.lines[i-1].y()
		if delta > 0 && delta <= 3*p.lines[i].size() {
			deltas = append(deltas, delta)
		}
	}
	if len(deltas) == 0 {
		return 0
	}
	return median(deltas)
}

func (p *para) hidden() bool {
	for _, l := range p.lines {
		if !l.hidden() {
			return false
		}
	}
	return true
}

func (p *para) charCount() int {
	n := 0
	for _, l := range p.lines {
		n += utf8.RuneCountInString(l.text())
	}
	return n
}

// keepsBreaks tells whether the lines of a paragraph were cut by hand:
// those of centered or right-aligned text and of code. Reflowing them
// would undo what the author meant.
func (p *para) keepsBreaks() bool {
	if len(p.lines) < 2 {
		return false
	}
	if p.align == "center" || p.align == "right" {
		return true
	}
	for _, l := range p.lines {
		for _, part := range l.parts {
			for _, s := range part.spans {
				if !isMonospaced(s.family) {
					return false
				}
			}
		}
	}
	return true
}

// lineBreak marks a kept line break inside the text of a span.
const lineBreak = "\n"

// spans joins the lines of a paragraph into continuous text, undoing
// the hyphenation at line ends unless the paragraph keeps its breaks.
func (p *para) spans() []span {
	var out []span
	keep := p.keepsBreaks()
	for i, l := range p.lines {
		var next []span
		for _, part := range l.parts {
			next = append(next, part.spans...)
		}
		if i > 0 && len(out) > 0 && len(next) > 0 {
			if keep {
				out[len(out)-1].text += lineBreak
			} else {
				out, next = joinLines(out, next)
			}
		}
		for _, s := range next {
			out = appendSpan(out, s)
		}
	}
	return out
}

func joinLines(out, next []span) ([]span, []span) {
	last := &out[len(out)-1]
	nextRune, _ := utf8.DecodeRuneInString(next[0].text)
	for _, hyphen := range []string{"-", "\u00ad", "¬"} {
		if strings.HasSuffix(last.text, hyphen) && unicode.IsLower(nextRune) {
			last.text = strings.TrimSuffix(last.text, hyphen)
			return out, next
		}
	}
	if !strings.HasSuffix(last.text, " ") {
		last.text += " "
	}
	return out, next
}

// stats describes the document's dominant typography.
type stats struct {
	bodySize float64
	family   string
	pitches  map[int]float64
	// justified: most long paragraphs reach both margins.
	justified bool
}

func sizeKey(size float64) int { return int(math.Round(size * 2)) }

func (st stats) pitchFor(size float64) float64 {
	if pitch, ok := st.pitches[sizeKey(size)]; ok {
		return pitch
	}
	return 1.2 * size
}

func collectStats(pages []*pageFlow) stats {
	sizeChars := map[int]int{}
	familyChars := map[string]int{}
	pitchVotes := map[int]map[int]int{}

	for _, flow := range pages {
		var prev *line
		for _, e := range flow.entries {
			if e.line == nil {
				prev = nil
				continue
			}
			for _, part := range e.line.parts {
				for _, s := range part.spans {
					n := utf8.RuneCountInString(s.text)
					sizeChars[sizeKey(s.size)] += n
					familyChars[s.family] += n
				}
			}
			if prev != nil && sizeKey(prev.size()) == sizeKey(e.line.size()) {
				delta := e.line.y() - prev.y()
				if delta >= 0.8*prev.size() && delta <= 3*prev.size() {
					key := sizeKey(prev.size())
					if pitchVotes[key] == nil {
						pitchVotes[key] = map[int]int{}
					}
					pitchVotes[key][int(math.Round(delta*2))]++
				}
			}
			prev = e.line
		}
	}

	st := stats{pitches: map[int]float64{}}
	if key, ok := bestKey(sizeChars); ok {
		st.bodySize = float64(key) / 2
	}
	st.family = bestString(familyChars)
	// A single pair of lines is no evidence of a line spacing: in a title
	// page, it is just the distance between the author and the date.
	const minVotes = 3
	for key, votes := range pitchVotes {
		if pitch, ok := bestKey(votes); ok && votes[pitch] >= minVotes {
			st.pitches[key] = float64(pitch) / 2
		}
	}
	return st
}

func bestKey(votes map[int]int) (int, bool) {
	best, bestVotes := 0, 0
	for key, n := range votes {
		if n > bestVotes || (n == bestVotes && key < best) {
			best, bestVotes = key, n
		}
	}
	return best, bestVotes > 0
}

func bestString(votes map[string]int) string {
	best, bestVotes := "", 0
	for key, n := range votes {
		if n > bestVotes || (n == bestVotes && key < best) {
			best, bestVotes = key, n
		}
	}
	return best
}

// segment groups a page's entries into paragraphs.
func segment(flow *pageFlow, st stats) []*para {
	var out []*para
	var cur *para
	flush := func() {
		if cur != nil {
			out = append(out, cur)
			cur = nil
		}
	}
	for i, e := range flow.entries {
		if e.figure != nil {
			flush()
			out = append(out, &para{figure: e.figure, page: flow.index, lastPage: flow.index})
			continue
		}
		var after *line
		if i+1 < len(flow.entries) {
			after = flow.entries[i+1].line
		}
		if cur != nil && !startsNew(cur, e.line, after, st) {
			cur.add(e.line)
			continue
		}
		flush()
		cur = newPara(e.line, flow.index)
	}
	flush()
	for _, r := range flow.rotated {
		// Its own bounds as column: no indent, no alignment to infer.
		out = append(out, newPara(&line{parts: []fragment{r}, colLeft: r.x0, colRight: r.x1}, flow.index))
	}
	return out
}

func newPara(l *line, page int) *para {
	p := &para{lines: []*line{l}, page: page, lastPage: page, list: l.label, bullet: l.bullet, textLeft: l.x0()}
	if l.textX > 0 {
		p.textLeft = l.textX
	}
	return p
}

func (p *para) add(l *line) {
	if len(p.lines) == 1 {
		p.textLeft = l.x0()
	}
	p.lines = append(p.lines, l)
}

// startsNew decides whether a line opens a new paragraph.
func startsNew(p *para, l, after *line, st stats) bool {
	prev := p.last()
	if isWrappedNumber(p, l) {
		l.label, l.textX = labelNone, 0
	}
	switch {
	case prev.isRow() || l.isRow():
		return true
	case l.y() <= prev.y(): // Jumped to another column.
		return true
	case l.x0() >= prev.x1() || l.x1() <= prev.x0():
		return true
	case math.Abs(l.size()-prev.size()) > 0.1*prev.size():
		return true
	case l.label != labelNone:
		return true
	case l.allBold() != prev.allBold():
		return true
	}

	expected := p.pitch()
	if expected == 0 {
		expected = st.pitchFor(prev.size())
	}
	if l.y()-prev.y() > 1.3*expected {
		return true
	}

	tol := math.Max(1.5, 0.15*l.size())
	centerA, centerB := (prev.x0()+prev.x1())/2, (l.x0()+l.x1())/2
	if math.Abs(centerA-centerB) < tol && math.Abs(prev.x0()-l.x0()) > tol {
		return false // Centered lines keep together.
	}
	if firstWordFits(p, l) {
		return true
	}

	indent := l.x0() - p.textLeft
	switch {
	case math.Abs(indent) <= tol:
		// Same indent as the line before and the next one back to the left:
		// a paragraph of one line, then the first line of another one.
		return len(p.lines) == 1 && p.list == labelNone && after != nil &&
			after.x0() < l.x0()-tol && endsSentence(prev.text())
	case indent > 0:
		// Second line further right: a hanging paragraph if the next
		// line stays there, otherwise this one opens a new paragraph. A
		// list item needs no such proof: its text is expected to hang.
		if len(p.lines) > 1 {
			return true
		}
		if p.list != labelNone {
			return indent > maxHangingEm*l.size()
		}
		if isCaption(p) {
			return indent > maxCaptionHangingEm*l.size()
		}
		// A line that wrapped mid-sentence goes on, wherever it hangs from.
		if first, _ := utf8.DecodeRuneInString(l.text()); unicode.IsLower(first) && !endsSentence(prev.text()) {
			return false
		}
		return after == nil || math.Abs(after.x0()-l.x0()) > tol
	default:
		// A first line indented over the rest is the normal shape.
		return p.list != labelNone || len(p.lines) > 1
	}
}

// isWrappedNumber recognizes a number that only looks like a list label
// because the text wrapped right before it, as in "shown in Figure" and
// "1. The next sentence": the line above stopped mid-sentence, at the end of
// its width, and the text stays on the same left edge.
func isWrappedNumber(p *para, l *line) bool {
	prev := p.last()
	return l.label == labelNumber && p.list == labelNone && !endsSentence(prev.text()) &&
		math.Abs(l.x0()-prev.x0()) <= math.Max(1.5, 0.15*l.size()) && !firstWordFits(p, l)
}

// isCaption tells whether a paragraph is the caption of a figure or table.
func isCaption(p *para) bool {
	return p.figure == nil && captionLabel.MatchString(p.first().text())
}

// firstWordFits reports whether the first word of l would have fit at
// the end of the previous line. If it would, that line did not wrap by
// itself: the author ended the paragraph there.
func firstWordFits(p *para, l *line) bool {
	right := math.Max(p.right(), l.x1())
	room := right - p.last().x1()
	text := l.text()
	word, _, _ := strings.Cut(text, " ")
	total := utf8.RuneCountInString(text)
	if total == 0 {
		return false
	}
	width := (l.x1() - l.x0()) * float64(utf8.RuneCountInString(word)) / float64(total)
	return room > 1.1*width+0.35*l.size()
}

// classify fills in the alignment and the list data of each paragraph.
func classify(paras []*para, st *stats) {
	long, justified := 0, 0
	for _, p := range paras {
		if p.figure != nil {
			continue
		}
		finishList(p)
		p.align = alignmentOf(p)
		if len(p.lines) >= 3 && p.list == labelNone {
			long++
			if p.align == "both" {
				justified++
			}
		}
	}
	finishLists(paras)
	st.justified = long > 0 && 2*justified >= long
	if !st.justified {
		return
	}
	// With two lines, one full line says nothing by itself: follow the
	// document's dominant style.
	for _, p := range paras {
		if p.figure == nil && len(p.lines) == 2 && p.align == "" && reachesRight(p.first(), p.first().colRight) {
			p.align = "both"
		}
	}
}

// finishList works out where the text of a list item starts. A label
// written as text keeps the shape it had, but a real bullet needs room:
// with no indent, each application would place the text its own way.
func finishList(p *para) {
	if p.list == labelNone {
		return
	}
	first := p.first()
	switch {
	case len(p.lines) >= 2 && (p.list == labelNumber || p.lines[1].x0() > first.x0()+1):
		p.textLeft = p.lines[1].x0()
	case first.textX > first.x0():
		p.textLeft = first.textX
	case p.list == labelBullet:
		p.textLeft = first.x0() + bulletAdvanceEm*first.size()
	default:
		p.textLeft = first.x0() + numberAdvanceEm*first.size()
	}
}

// finishLists works on each run of consecutive bullets: see
// assignListLevels and shareListIndent.
func finishLists(paras []*para) {
	for i := 0; i < len(paras); {
		j := i
		for j < len(paras) && paras[j].figure == nil && paras[j].list == labelBullet {
			j++
		}
		if j > i {
			assignListLevels(paras[i:j])
			shareListIndent(paras[i:j])
		}
		i = max(j, i+1)
	}
}

// assignListLevels ranks the indents of a list: the distance to the margin
// says nothing, a list may be indented as a whole, but deeper items of the
// same list are one level further.
func assignListLevels(items []*para) {
	indents := make([]float64, len(items))
	for i, p := range items {
		indents[i] = p.first().x0()
	}
	sort.Float64s(indents)
	for _, p := range items {
		level, last := 0, indents[0]
		for _, indent := range indents {
			if indent-last > 3 {
				level++
				last = indent
			}
			if indent >= p.first().x0() {
				break
			}
		}
		p.level = min(level, 2)
	}
}

// shareListIndent extends to the one-line items of a level, whose label
// and text may come in one piece, the indent measured on the longer ones:
// otherwise the text of a single list would start at two different places.
func shareListIndent(items []*para) {
	measured := map[int][]float64{}
	for _, p := range items {
		if hanging := p.textLeft - p.first().x0(); len(p.lines) > 1 && hanging > 0 {
			measured[p.level] = append(measured[p.level], hanging)
		}
	}
	for _, p := range items {
		first := p.first()
		if hangings := measured[p.level]; len(hangings) > 0 && len(p.lines) == 1 && first.textX <= first.x0() {
			p.textLeft = first.x0() + median(hangings)
		}
	}
}

func reachesRight(l *line, colRight float64) bool {
	return colRight >= 0 && math.Abs(l.x1()-colRight) < 2
}

// alignmentOf infers the alignment from the shape of the text block.
func alignmentOf(p *para) string {
	if p.list != labelNone || p.first().isRow() {
		return ""
	}
	if len(p.lines) == 1 {
		return singleLineAlignment(p.first())
	}
	const tol = 2.0
	lefts, rights, centers := true, true, true
	minX0, maxX0 := math.Inf(1), math.Inf(-1)
	for i, l := range p.lines {
		minX0 = math.Min(minX0, l.x0())
		maxX0 = math.Max(maxX0, l.x0())
		// A first-line indent or a short last line break no pattern.
		if i > 1 && math.Abs(l.x0()-p.lines[1].x0()) > tol {
			lefts = false
		}
		if i < len(p.lines)-1 && math.Abs(l.x1()-p.first().x1()) > tol {
			rights = false
		}
		if math.Abs((l.x0()+l.x1())/2-(p.first().x0()+p.first().x1())/2) > tol {
			centers = false
		}
	}
	switch {
	case maxX0-minX0 > tol && centers:
		return "center"
	case lefts && rights && len(p.lines) >= 3:
		return "both"
	case rights && maxX0-minX0 > tol && math.Abs(p.last().x1()-p.first().x1()) <= tol &&
		minX0 > p.first().colLeft+tol:
		// Touching the left side too, it is just a full text with an indent.
		return "right"
	default:
		return ""
	}
}

func singleLineAlignment(l *line) string {
	if l.colLeft < 0 || l.colRight <= l.colLeft {
		return ""
	}
	width := l.colRight - l.colLeft
	if l.x1()-l.x0() >= 0.85*width {
		return ""
	}
	center := (l.colLeft + l.colRight) / 2
	switch {
	case math.Abs((l.x0()+l.x1())/2-center) < 3 && l.x0()-l.colLeft > 12:
		return "center"
	case math.Abs(l.x1()-l.colRight) < 3 && l.x0()-l.colLeft > 0.3*width:
		return "right"
	default:
		return ""
	}
}

// markHeadings assigns outline levels: the sizes above the body text
// rank from largest to smallest, and short all-bold lines at body size
// come right after them.
func markHeadings(paras []*para, st stats) {
	if st.bodySize == 0 {
		return
	}
	levels := map[int]bool{}
	candidates := func(p *para) bool {
		return p.figure == nil && p.list != labelBullet && !p.first().isRow() &&
			len(p.lines) <= 3 && p.charCount() <= 200
	}
	for _, p := range paras {
		if candidates(p) && p.first().size() >= 1.12*st.bodySize {
			levels[sizeKey(p.first().size())] = true
		}
	}
	sizes := make([]int, 0, len(levels))
	for key := range levels {
		sizes = append(sizes, key)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(sizes)))
	rank := map[int]int{}
	for i, key := range sizes {
		rank[key] = min(i+1, 3)
	}

	for _, p := range paras {
		if !candidates(p) {
			continue
		}
		if level, ok := rank[sizeKey(p.first().size())]; ok {
			p.setHeading(level)
			continue
		}
		if len(p.lines) == 1 && p.first().allBold() && p.charCount() <= 100 &&
			math.Abs(p.first().size()-st.bodySize) < 0.5 && !endsSentence(p.first().text()) {
			p.setHeading(min(len(sizes)+1, 3))
		}
	}
}

// setHeading also drops any list data: in "1. Introduction" the number
// is part of the heading, not a list label with a hanging indent.
func (p *para) setHeading(level int) {
	p.heading = level
	p.list = labelNone
	if len(p.lines) == 1 {
		p.textLeft = p.first().x0()
	}
}

func endsSentence(text string) bool {
	trimmed := strings.TrimRight(text, " ”\"')»")
	if trimmed == "" {
		return false
	}
	switch trimmed[len(trimmed)-1] {
	case '.', ',', ';', ':', '!', '?':
		return true
	}
	return false
}

// mergeContinuations rejoins a paragraph that the end of a page or
// column cut in two. What a typesetter floats to the break (figures,
// captions, listings, footnotes) may lie between both halves, so it ends
// up after the rejoined paragraph.
func mergeContinuations(paras []*para, st stats) []*para {
	var out []*para
	for _, p := range paras {
		if a := continuationOf(out, p, st); a != nil {
			a.lines = append(a.lines, p.lines...)
			a.lastPage = max(a.lastPage, p.lastPage)
			continue
		}
		out = append(out, p)
	}
	return out
}

// maxFloatPages is how far back the first half of a paragraph can be: a
// full page of figures is common, several in a row are not.
const maxFloatPages = 2

func continuationOf(out []*para, p *para, st stats) *para {
	if !p.afterJump || p.heading != 0 || p.list != labelNone || isSetApart(p, st) {
		return nil
	}
	for i := len(out) - 1; i >= 0; i-- {
		a := out[i]
		if p.page-a.lastPage > maxFloatPages {
			return nil
		}
		// A short line on its own is complete, and most likely a caption.
		if isSetApart(a, st) || (len(a.lines) == 1 && !fillsLine(a)) {
			continue
		}
		if continues(a, p) {
			return a
		}
		return nil
	}
	return nil
}

// isSetApart recognizes what does not belong to the running text and may
// stand in the middle of it: figures, captions, tables, listings, footnotes.
func isSetApart(p *para, st stats) bool {
	if p.figure != nil {
		return true
	}
	first := p.first()
	return p.align == "center" || p.keepsBreaks() || first.isRow() || isRotated(p) || isCaption(p) ||
		first.size() < 0.95*st.bodySize || isMonospaced(firstFamily(p))
}

func firstFamily(p *para) string {
	return p.first().parts[0].spans[0].family
}

// fillsLine tells whether the last line of a paragraph reaches the right
// side of its text: it wrapped there, so the text was not over yet.
func fillsLine(p *para) bool {
	l := p.last()
	left, right := p.left(), math.Max(p.right(), l.colRight)
	return l.x1() >= right-0.15*(right-left)
}

func isRotated(p *para) bool {
	return p.figure == nil && p.first().parts[0].angle != 0
}

// continues tells whether b carries on the text of a. A first line that
// starts in lowercase says so by itself. Otherwise a must have stopped
// mid-sentence at a full line, and b must not open with an indent.
func continues(a, b *para) bool {
	if a.heading != 0 || a.last().isRow() ||
		math.Abs(a.last().size()-b.first().size()) > 0.05*a.last().size() ||
		endsSentence(strings.TrimSpace(a.last().text())) {
		return false
	}
	first, _ := utf8.DecodeRuneInString(b.first().text())
	if unicode.IsLower(first) {
		return true
	}
	indented := len(b.lines) > 1 && b.first().x0()-b.lines[1].x0() > 1
	return fillsLine(a) && !indented
}
