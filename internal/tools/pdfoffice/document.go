package pdfoffice

import (
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// pageFlow is one page after working out its reading order.
type pageFlow struct {
	index   int
	page    *Page
	entries []entry
	rotated []fragment
}

func newPageFlow(index int, page *Page, gapEm float64) *pageFlow {
	frags, rotated := buildFragments(page.readableRuns(), gapEm)
	items := make([]item, 0, len(frags)+len(page.Images))
	for i := range frags {
		items = append(items, fragmentItem(&frags[i]))
	}
	for i := range page.Images {
		items = append(items, figureItem(&page.Images[i]))
	}
	var leaves []leaf
	xyCut(items, -1, -1, &leaves)

	flow := &pageFlow{index: index, page: page, rotated: rotated}
	for _, lf := range leaves {
		flow.entries = append(flow.entries, leafEntries(lf)...)
	}
	return flow
}

// margins are the text bounds of the document, in points.
type margins struct {
	left, right, top, bottom float64
}

// document is the whole PDF after inferring its structure.
type document struct {
	pages   []*pageFlow
	stats   stats
	margins margins
	width   float64
	height  float64
	paras   []*para
	header  []furnitureLine
	footer  []furnitureLine
	// titlePage: the first page shows neither the header nor the footer.
	titlePage bool
	// firstNumber is the page number the first page would have, as the
	// numbered pages tell; 1 unless, say, the count starts after the cover.
	firstNumber int
}

// analyze infers the structure of the document. flowing is for Word,
// where the text reflows: repeated headers and footers leave the body
// and paragraphs cut by a page or column are rejoined. Slides keep every
// element in place, so they need neither.
func analyze(pages []Page, flowing bool) *document {
	doc := &document{firstNumber: 1}
	gapEm := slideGapEm
	if flowing {
		gapEm = columnGapEm
	}
	for i := range pages {
		doc.pages = append(doc.pages, newPageFlow(i, &pages[i], gapEm))
	}
	doc.width, doc.height = dominantPageSize(pages)
	if flowing {
		extractFurniture(doc)
	}
	doc.stats = collectStats(doc.pages)
	doc.margins = measureMargins(doc.pages, doc.width, doc.height)
	resolveColumns(doc)
	doc.paras = buildParagraphs(doc, flowing)
	return doc
}

func dominantPageSize(pages []Page) (w, h float64) {
	votes := map[[2]int]int{}
	for _, p := range pages {
		votes[[2]int{int(math.Round(p.Width)), int(math.Round(p.Height))}]++
	}
	var best [2]int
	bestVotes := 0
	for size, n := range votes {
		if n > bestVotes || (n == bestVotes && (size[0] < best[0] || (size[0] == best[0] && size[1] < best[1]))) {
			best, bestVotes = size, n
		}
	}
	return float64(best[0]), float64(best[1])
}

// measureMargins works across pages, so that no single page decides.
// Most pages have a line as wide as the text, whereas code may stick out
// of it, so the sides use the median page and leave code out. Only some
// pages fill up, and a cover or a page that ends early just says how much
// was left blank, so the top and bottom use a low quantile. The limits keep
// a document of sparse pages (slides, above all) from running out of room.
func measureMargins(pages []*pageFlow, width, height float64) margins {
	var lefts, rights, tops, bottoms []float64
	for _, flow := range pages {
		x0, x1, top, bottom := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for _, e := range flow.entries {
			if e.line == nil {
				continue
			}
			top = math.Min(top, e.top)
			bottom = math.Max(bottom, e.line.y()+descentEm*e.line.size())
			if !isMonospaced(e.line.parts[0].spans[0].family) {
				x0 = math.Min(x0, e.line.x0())
				x1 = math.Max(x1, e.line.x1())
			}
		}
		if !math.IsInf(x0, 1) {
			lefts = append(lefts, x0)
			rights = append(rights, flow.page.Width-x1)
		}
		if !math.IsInf(top, 1) {
			tops = append(tops, top)
			bottoms = append(bottoms, flow.page.Height-bottom)
		}
	}
	const fallback = 72.0
	m := margins{left: fallback, right: fallback, top: fallback, bottom: fallback}
	if len(lefts) > 0 {
		m.left = clampMargin(median(lefts), 0.25*width)
		m.right = clampMargin(median(rights), 0.25*width)
	}
	if len(tops) > 0 {
		m.top = clampMargin(lowQuantile(tops), 0.2*height)
		m.bottom = clampMargin(lowQuantile(bottoms), 0.2*height)
	}
	return m
}

func clampMargin(value, largest float64) float64 {
	const smallest = 18.0
	return math.Min(math.Max(value, smallest), largest)
}

func lowQuantile(values []float64) float64 {
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	return sorted[len(sorted)/4]
}

func median(values []float64) float64 {
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	return sorted[len(sorted)/2]
}

// resolveColumns replaces the "page margins" placeholder of the lines
// that are not inside a detected column.
func resolveColumns(doc *document) {
	for _, flow := range doc.pages {
		right := flow.page.Width - doc.margins.right
		for _, e := range flow.entries {
			if e.line != nil && e.line.colLeft < 0 {
				e.line.colLeft, e.line.colRight = doc.margins.left, right
			}
		}
	}
}

func buildParagraphs(doc *document, flowing bool) []*para {
	var all []*para
	for _, flow := range doc.pages {
		paras := segment(flow, doc.stats)
		for i, p := range paras {
			p.afterJump = i == 0 || isRotated(p)
			if i > 0 && p.figure == nil && paras[i-1].figure == nil &&
				p.first().y() <= paras[i-1].last().y() {
				p.afterJump = true
			}
		}
		all = append(all, paras...)
	}
	classify(all, &doc.stats)
	markHeadings(all, doc.stats)
	if flowing {
		all = mergeContinuations(all, doc.stats)
		placeParagraphs(all, doc)
	}
	return all
}

// placeParagraphs converts the distances on the page into the spacing
// of a flowing document, and keeps the page breaks that matter: the end
// of a cover or of a chapter. Where a page or column ends there is no
// distance to measure, nor is there for what a rejoined paragraph left out
// of order: those get the separation that is usual in the document.
func placeParagraphs(paras []*para, doc *document) {
	if len(paras) == 0 {
		return
	}
	// Up to where it stood on its page, so that a cover keeps its look.
	first := paras[0]
	limit := 0.4 * doc.pages[first.page].page.Height
	first.before = math.Max(math.Min(paraTop(first)-doc.margins.top, limit), 0)

	var bodyGaps, headingGaps []float64
	var unmeasured []int
	for i := 1; i < len(paras); i++ {
		p, prev := paras[i], paras[i-1]
		switch {
		case p.page > prev.lastPage && endsChapter(prev, p, doc):
			p.pageBreak = true
		case p.page != prev.lastPage || p.afterJump:
			unmeasured = append(unmeasured, i)
		default:
			p.before = spacingBetween(prev, p)
			switch {
			case p.heading > 0:
				headingGaps = append(headingGaps, p.before)
			case prev.heading == 0 && !isSetApart(p, doc.stats) && !isSetApart(prev, doc.stats):
				bodyGaps = append(bodyGaps, p.before)
			}
		}
	}

	// With no blank space between paragraphs, an indent already marks them;
	// what is set apart from the text needs some space anyway.
	body := doc.stats.bodySize
	bodyGap := usualGap(bodyGaps, 0)
	headingGap := usualGap(headingGaps, body)
	for _, i := range unmeasured {
		p, prev := paras[i], paras[i-1]
		switch {
		case p.heading > 0:
			p.before = headingGap
		case isSetApart(p, doc.stats) || isSetApart(prev, doc.stats):
			p.before = math.Max(bodyGap, body)
		default:
			p.before = bodyGap
		}
	}
}

func usualGap(gaps []float64, fallback float64) float64 {
	if len(gaps) == 0 {
		return fallback
	}
	return median(gaps)
}

// endsChapter tells whether a page was left unfinished on purpose. Some
// blank space at the end proves nothing, since the next heading and its
// first lines may just not have fit, and even more space may be due to a
// figure that did not fit: what comes next has to look like a new start.
func endsChapter(prev, next *para, doc *document) bool {
	page := doc.pages[prev.lastPage].page
	free := page.Height - doc.margins.bottom - paraBottom(prev)
	return free > 6*doc.stats.bodySize && (next.heading > 0 || prev.lastPage == 0)
}

func paraTop(p *para) float64 {
	if p.figure != nil {
		return p.figure.Y
	}
	return p.first().y() - ascentEm*p.first().size()
}

func paraBottom(p *para) float64 {
	if p.figure != nil {
		return p.figure.Y + p.figure.Height
	}
	return p.last().y() + descentEm*p.last().size()
}

// spacingBetween is the white space left between two paragraphs, beyond
// what the line height of the second one already accounts for.
func spacingBetween(a, b *para) float64 {
	gap := paraTop(b) - paraBottom(a)
	if b.figure == nil && a.figure == nil {
		leading := 0.2 * b.first().size()
		if pitch := b.pitch(); pitch > 0 {
			leading = pitch - b.first().size()
		}
		gap -= math.Max(leading, 0)
	}
	if gap < 1 {
		return 0
	}
	return math.Min(gap, 72)
}

// furnitureLine is a header or footer line.
type furnitureLine struct {
	line *line
	// pageField holds, per part, whether each digit group of its text
	// is the page number (it varies between pages).
	pageField [][]bool
}

var digitGroups = regexp.MustCompile(`\d+`)

const (
	// furnitureZone is the fraction of the page height, at the top and at
	// the bottom, where running headers and footers live. It can be generous:
	// to count, a line must repeat in the same place along the document.
	furnitureZone = 0.2
	// lowPageNumberZone is where a number that is also the last thing on
	// the page can only be its page number.
	lowPageNumberZone = 0.25
)

type furnitureSeen struct {
	first     *line
	firstPage int
	second    *line
	y         float64
	pages     map[int]bool
	isOnTop   bool
}

// pageNumberOnly matches a line that holds nothing but a page number:
// "12", "- 12 -", "[iv]".
var pageNumberOnly = regexp.MustCompile(`^[^\pL\pN]*(\d+|[ivxlcIVXLC]+)[^\pL\pN]*$`)

// extractFurniture pulls out of the reading flow the lines repeated at
// the top or bottom of the pages, which would otherwise end up in the
// middle of the text. Digits count as equal, or page numbers would make
// every occurrence look different. A lone page number leaves the text even
// if it does not repeat, as on a first page numbered unlike the rest.
func extractFurniture(doc *document) {
	pages := doc.pages
	seen := map[string]*furnitureSeen{}
	var order []string
	for _, flow := range pages {
		for _, e := range flow.entries {
			key, top := furnitureKey(flow, e)
			if key == "" {
				continue
			}
			s, ok := seen[key]
			if !ok {
				s = &furnitureSeen{first: e.line, firstPage: flow.index, y: e.line.y(), pages: map[int]bool{}, isOnTop: top}
				seen[key] = s
				order = append(order, key)
			}
			if math.Abs(e.line.y()-s.y) > 8 {
				continue
			}
			if !s.pages[flow.index] && e.line != s.first && s.second == nil {
				s.second = e.line
			}
			s.pages[flow.index] = true
		}
	}

	needed := max(2, int(math.Ceil(0.4*float64(len(pages)))))
	repeated := map[string]bool{}
	onFirstPage := false
	for _, key := range order {
		s := seen[key]
		if len(s.pages) < needed {
			continue
		}
		repeated[key] = true
		// Roman numerals cannot be told from fixed text, so they do not
		// become a field: printing one of them on every page would be wrong.
		if isPageNumber(s.first) && !digitGroups.MatchString(s.first.text()) {
			continue
		}
		fl := furnitureLine{line: s.first, pageField: pageFields(s.first, s.second)}
		if s.isOnTop {
			doc.header = append(doc.header, fl)
		} else {
			doc.footer = append(doc.footer, fl)
		}
		onFirstPage = onFirstPage || s.pages[0]
		if doc.firstNumber == 1 {
			doc.firstNumber = firstPageNumber(fl, s.firstPage)
		}
	}
	doc.titlePage = !onFirstPage && len(doc.header)+len(doc.footer) > 0

	for _, flow := range pages {
		lowest := lowestLine(flow)
		kept := flow.entries[:0]
		for _, e := range flow.entries {
			key, _ := furnitureKey(flow, e)
			if key != "" && (isPageNumber(e.line) ||
				repeated[key] && math.Abs(e.line.y()-seen[key].y) <= 8) {
				continue
			}
			// Large bottom margins push the number above the usual zone.
			if e.line != nil && e.line == lowest && isPageNumber(e.line) &&
				e.line.y() > (1-lowPageNumberZone)*flow.page.Height {
				continue
			}
			kept = append(kept, e)
		}
		flow.entries = kept
	}
}

// firstPageNumber works out the number of the first page from a line that
// shows a page number on the given page. 1 when it says nothing.
func firstPageNumber(fl furnitureLine, page int) int {
	for i, part := range fl.line.parts {
		for j, digits := range digitGroups.FindAllString(part.text(), -1) {
			if !fl.pageField[i][j] {
				continue
			}
			number, err := strconv.Atoi(digits)
			if err != nil || number < page {
				return 1
			}
			return number - page
		}
	}
	return 1
}

func lowestLine(flow *pageFlow) *line {
	var lowest *line
	for _, e := range flow.entries {
		if e.line != nil && (lowest == nil || e.line.y() > lowest.y()) {
			lowest = e.line
		}
	}
	return lowest
}

func isPageNumber(l *line) bool {
	return !l.isRow() && pageNumberOnly.MatchString(strings.TrimSpace(l.text()))
}

func furnitureKey(flow *pageFlow, e entry) (key string, top bool) {
	if e.line == nil {
		return "", false
	}
	h := flow.page.Height
	switch y := e.line.y(); {
	case y < furnitureZone*h:
		top = true
	case y > (1-furnitureZone)*h:
		top = false
	default:
		return "", false
	}
	text := "#"
	if !isPageNumber(e.line) {
		text = digitGroups.ReplaceAllString(e.line.text(), "#")
		text = strings.ToLower(strings.Join(strings.Fields(text), ""))
	}
	if text == "" {
		return "", false
	}
	if top {
		return "t:" + text, true
	}
	return "b:" + text, false
}

// pageFields compares two occurrences of a repeated line to tell which
// digit groups change from page to page: those are the page number,
// the others ("de 10", "2026") are fixed text.
func pageFields(a, b *line) [][]bool {
	out := make([][]bool, len(a.parts))
	for i, part := range a.parts {
		digits := digitGroups.FindAllString(part.text(), -1)
		out[i] = make([]bool, len(digits))
		if b == nil || i >= len(b.parts) {
			continue
		}
		other := digitGroups.FindAllString(b.parts[i].text(), -1)
		if len(other) != len(digits) {
			continue
		}
		for j := range digits {
			out[i][j] = digits[j] != other[j]
		}
	}
	return out
}
