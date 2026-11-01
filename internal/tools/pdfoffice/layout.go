package pdfoffice

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// Tunables of the text reconstruction, as fractions of the font size
// ("em") unless noted. A PDF only stores glyphs at positions: words,
// lines and columns all have to be inferred from the distances.
const (
	// The vertical band a glyph occupies around its baseline.
	ascentEm  = 0.8
	descentEm = 0.2
	// A wider horizontal gap means a space between words.
	wordGapEm = 0.16
	// A wider one means separate cells or columns, not the same text. On a
	// slide nothing reflows, so a smaller gap is enough to keep each piece
	// where it was: at worst, a line is left in two boxes side by side.
	columnGapEm = 2.0
	slideGapEm  = 0.8
	// A gap this wide also separates cells, if it opens at the same X in
	// at least cellRows lines in a row: narrow table columns.
	cellGapEm = 0.5
	cellRows  = 3
	// Below this angle (degrees) text is treated as horizontal.
	maxHorizontalAngle = 1.0
)

// span is a stretch of text with uniform formatting.
type span struct {
	text   string
	family string
	size   float64
	bold   bool
	italic bool
	color  string
	vert   string // "", "superscript" or "subscript"
}

func (s span) sameStyle(o span) bool {
	return s.family == o.family && math.Abs(s.size-o.size) < 0.25 && s.bold == o.bold &&
		s.italic == o.italic && s.color == o.color && s.vert == o.vert
}

func appendSpan(spans []span, s span) []span {
	if s.text == "" {
		return spans
	}
	if n := len(spans); n > 0 && spans[n-1].sameStyle(s) {
		spans[n-1].text += s.text
		return spans
	}
	return append(spans, s)
}

// fragment is text on one baseline with no large gap inside it.
type fragment struct {
	x0, x1, y, size float64
	// secondX is where the second run starts (0 with a single run): the
	// exact text position after a bullet drawn as a separate run.
	secondX float64
	// firstRun tells whether secondX really follows a list label.
	firstRun string
	// angle is non-zero only for rotated text, which stays on its own.
	angle  float64
	spans  []span
	hidden bool
}

func (f fragment) text() string {
	var b strings.Builder
	for _, s := range f.spans {
		b.WriteString(s.text)
	}
	return b.String()
}

func (f fragment) allBold() bool {
	for _, s := range f.spans {
		if !s.bold && strings.TrimSpace(s.text) != "" {
			return false
		}
	}
	return true
}

// cleanText removes what XML cannot carry and normalizes white space.
func cleanText(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			return ' '
		case r == unicode.ReplacementChar || unicode.IsControl(r):
			return -1
		default:
			return r
		}
	}, s)
}

// buildFragments groups the runs of a page into fragments, cutting them
// at gaps wider than gapEm. Rotated runs come back apart: they do not take
// part in the reading order.
func buildFragments(runs []Run, gapEm float64) (frags []fragment, rotated []fragment) {
	horizontal := make([]Run, 0, len(runs))
	for _, r := range runs {
		r.Text = cleanText(r.Text)
		if strings.TrimSpace(r.Text) == "" || r.Size <= 0 {
			continue
		}
		if math.Abs(r.Angle) > maxHorizontalAngle {
			rotated = append(rotated, newFragment([]Run{r}))
			continue
		}
		horizontal = append(horizontal, r)
	}
	sort.SliceStable(horizontal, func(i, j int) bool {
		if horizontal[i].Y != horizontal[j].Y {
			return horizontal[i].Y < horizontal[j].Y
		}
		return horizontal[i].X < horizontal[j].X
	})

	bands := groupBands(horizontal)
	for _, band := range bands {
		sort.SliceStable(band, func(i, j int) bool { return band[i].X < band[j].X })
	}
	cuts := alignedCuts(bands)
	for i, band := range bands {
		frags = append(frags, splitBand(band, cuts[i], gapEm)...)
	}
	return frags, rotated
}

// cellStart is a run that follows a visible gap in its band.
type cellStart struct {
	run int
	x   float64
}

func cellStarts(band []Run) []cellStart {
	var starts []cellStart
	end := band[0].X + band[0].Width
	for j := 1; j < len(band); j++ {
		r := band[j]
		if r.X-end >= cellGapEm*r.Size {
			starts = append(starts, cellStart{j, r.X})
		}
		end = math.Max(end, r.X+r.Width)
	}
	return starts
}

// alignedCuts finds the runs that open a table cell although the gap
// before them is small: only their alignment with the lines around them
// tells them from the words of a sentence. A line with nothing at that X
// is an empty cell and does not break the column; one with text running
// across it does.
func alignedCuts(bands [][]Run) []map[int]bool {
	starts := make([][]cellStart, len(bands))
	for i, band := range bands {
		starts[i] = cellStarts(band)
	}
	cuts := make([]map[int]bool, len(bands))
	for i := range bands {
		cuts[i] = map[int]bool{}
		for _, start := range starts[i] {
			rows := 1 + columnRun(bands, starts, i, start.x, -1) + columnRun(bands, starts, i, start.x, 1)
			if rows >= cellRows {
				cuts[i][start.run] = true
			}
		}
	}
	return cuts
}

// columnRun counts the lines that carry on a column at x, going up or down
// from band i until the column or the block of text ends.
func columnRun(bands [][]Run, starts [][]cellStart, i int, x float64, step int) int {
	const tolerance = 1.5
	count := 0
	y, size := bands[i][0].Y, bands[i][0].Size
	for k := i + step; k >= 0 && k < len(bands); k += step {
		next := bands[k][0]
		if math.Abs(next.Y-y) > 3*math.Max(size, next.Size) {
			break
		}
		y, size = next.Y, next.Size
		found := false
		for _, s := range starts[k] {
			found = found || math.Abs(s.x-x) <= tolerance
		}
		if found {
			count++
			continue
		}
		for _, r := range bands[k] {
			if r.X-tolerance < x && x < r.X+r.Width+tolerance {
				return count
			}
		}
	}
	return count
}

// band is a set of runs sharing a horizontal strip of the page. Its
// extent comes from its largest run, so that a superscript can neither
// define the strip nor drag the next line into it.
type band struct {
	runs        []Run
	top, bottom float64
	size        float64
}

func runExtent(r Run) (top, bottom float64) {
	return r.Y - ascentEm*r.Size, r.Y + descentEm*r.Size
}

func groupBands(runs []Run) [][]Run {
	var bands []*band
	for _, r := range runs {
		top, bottom := runExtent(r)
		var best *band
		bestOverlap := 0.0
		// Runs are sorted by Y: only the latest bands can still overlap.
		for i := len(bands) - 1; i >= 0 && bands[i].bottom+bands[i].size > top; i-- {
			b := bands[i]
			overlap := math.Min(bottom, b.bottom) - math.Max(top, b.top)
			required := 0.5 * math.Min(bottom-top, b.bottom-b.top)
			if overlap >= required && overlap > bestOverlap {
				best, bestOverlap = b, overlap
			}
		}
		if best == nil {
			bands = append(bands, &band{runs: []Run{r}, top: top, bottom: bottom, size: r.Size})
			continue
		}
		best.runs = append(best.runs, r)
		if r.Size > best.size {
			best.top, best.bottom, best.size = top, bottom, r.Size
		}
	}
	out := make([][]Run, len(bands))
	for i, b := range bands {
		out[i] = b.runs
	}
	return out
}

// splitBand cuts a band of X-sorted runs at the gaps wider than gapEm and
// at the given cell starts.
func splitBand(runs []Run, cuts map[int]bool, gapEm float64) []fragment {
	var out []fragment
	var cur []Run
	end := 0.0
	for i, r := range runs {
		if n := len(cur); n > 0 {
			if isOverprint(cur[n-1], r) {
				continue
			}
			if cuts[i] || r.X-end > gapEm*math.Max(r.Size, cur[n-1].Size) {
				out = append(out, newFragment(cur))
				cur = nil
				end = 0
			}
		}
		cur = append(cur, r)
		end = math.Max(end, r.X+r.Width)
	}
	if len(cur) > 0 {
		out = append(out, newFragment(cur))
	}
	return out
}

// isOverprint spots text painted twice to fake bold.
func isOverprint(a, b Run) bool {
	return a.Text == b.Text && math.Abs(a.X-b.X) < 1.5 && math.Abs(a.Y-b.Y) < 1.5
}

// newFragment builds a fragment from X-sorted runs. The run with the
// most characters sets the baseline, so the rest can be recognized as
// superscripts or subscripts of it.
func newFragment(runs []Run) fragment {
	base := runs[0]
	for _, r := range runs {
		if len(r.Text) > len(base.Text) {
			base = r
		}
	}
	f := fragment{
		x0: runs[0].X, y: base.Y, size: base.Size, hidden: true,
		firstRun: strings.TrimSpace(runs[0].Text), angle: runs[0].Angle,
	}
	end := runs[0].X
	for i, r := range runs {
		if i == 1 {
			f.secondX = r.X
		}
		if i > 0 && r.X-end > wordGapEm*base.Size && !endsWithSpace(f.spans) && !startsWithSpace(r.Text) {
			f.spans = appendSpan(f.spans, runSpan(r, " ", base))
		}
		f.spans = appendSpan(f.spans, runSpan(r, r.Text, base))
		end = math.Max(end, r.X+r.Width)
		f.hidden = f.hidden && r.Hidden
	}
	f.x1 = end
	f.spans = trimSpans(f.spans)
	return f
}

func runSpan(r Run, text string, base Run) span {
	style := parseFont(r.Font, r.Generic)
	s := span{
		text:   text,
		family: style.family,
		size:   r.Size,
		bold:   r.Bold || style.bold,
		italic: r.Italic || style.italic,
		color:  r.Color,
	}
	if r.Size < 0.85*base.Size && math.Abs(r.Y-base.Y) > 0.08*base.Size {
		s.vert = "subscript"
		if r.Y < base.Y {
			s.vert = "superscript"
		}
		// Word and PowerPoint shrink this text on their own.
		s.size = base.Size
	}
	return s
}

func endsWithSpace(spans []span) bool {
	if len(spans) == 0 {
		return true
	}
	t := spans[len(spans)-1].text
	return t == "" || strings.HasSuffix(t, " ") || strings.HasSuffix(t, " ")
}

func startsWithSpace(s string) bool {
	return strings.HasPrefix(s, " ") || strings.HasPrefix(s, " ")
}

func trimSpans(spans []span) []span {
	for len(spans) > 0 {
		spans[0].text = strings.TrimLeft(spans[0].text, " ")
		if spans[0].text != "" {
			break
		}
		spans = spans[1:]
	}
	for len(spans) > 0 {
		last := len(spans) - 1
		spans[last].text = strings.TrimRight(spans[last].text, " ")
		if spans[last].text != "" {
			break
		}
		spans = spans[:last]
	}
	return spans
}

// item is anything with a box that takes part in the reading order.
type item struct {
	x0, x1, top, bottom float64
	frag                *fragment
	figure              *Image
}

func fragmentItem(f *fragment) item {
	return item{
		x0: f.x0, x1: f.x1,
		top: f.y - ascentEm*f.size, bottom: f.y + descentEm*f.size,
		frag: f,
	}
}

func figureItem(img *Image) item {
	return item{
		x0: img.X, x1: img.X + img.Width,
		top: img.Y, bottom: img.Y + img.Height,
		figure: img,
	}
}

// leaf is a part of the page with no further columns. colLeft and
// colRight are the bounds of its column; negative values stand for "the
// page margins", which are only known once every page has been read.
type leaf struct {
	items             []item
	colLeft, colRight float64
}

// xyCut orders the items for reading with a recursive X-Y cut: first it
// looks for a gutter between columns, then for the widest horizontal
// gap, so that a title or footer spanning the page never blocks the
// detection of the columns between them.
func xyCut(items []item, colLeft, colRight float64, out *[]leaf) {
	if len(items) > 1 {
		if left, right, ok := verticalCut(items); ok {
			l0, l1 := itemBounds(left)
			r0, r1 := itemBounds(right)
			xyCut(left, l0, l1, out)
			xyCut(right, r0, r1, out)
			return
		}
		if top, bottom, ok := horizontalCut(items); ok {
			xyCut(top, colLeft, colRight, out)
			xyCut(bottom, colLeft, colRight, out)
			return
		}
	}
	if len(items) > 0 {
		*out = append(*out, leaf{items: items, colLeft: colLeft, colRight: colRight})
	}
}

func itemBounds(items []item) (x0, x1 float64) {
	x0, x1 = math.Inf(1), math.Inf(-1)
	for _, it := range items {
		x0 = math.Min(x0, it.x0)
		x1 = math.Max(x1, it.x1)
	}
	return x0, x1
}

// verticalCut splits the items at their widest vertical gutter, as long
// as both sides look like columns of running text. Tables also have
// gutters, but cutting them would read each column to the end before
// moving on, scrambling every row.
func verticalCut(items []item) (left, right []item, ok bool) {
	sorted := append([]item(nil), items...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].x0 < sorted[j].x0 })

	reach := sorted[0].x1
	bestStart, bestWidth := 0.0, 0.0
	for _, it := range sorted[1:] {
		if gap := it.x0 - reach; gap > bestWidth {
			bestStart, bestWidth = reach, gap
		}
		reach = math.Max(reach, it.x1)
	}
	if bestWidth < math.Max(8, 0.6*medianSize(items)) {
		return nil, nil, false
	}
	for _, it := range items {
		if it.x1 <= bestStart {
			left = append(left, it)
		} else {
			right = append(right, it)
		}
	}
	x0, x1 := itemBounds(items)
	total := x1 - x0
	if !isColumn(left, total) || !isColumn(right, total) {
		return nil, nil, false
	}
	return left, right, true
}

func isColumn(side []item, total float64) bool {
	if len(side) < 3 {
		return false
	}
	x0, x1 := itemBounds(side)
	width := x1 - x0
	if width < 72 || width < 0.2*total {
		return false
	}
	// A side holding several columns itself is still fine.
	if _, _, ok := verticalCut(side); ok {
		return true
	}
	var chars []int
	wide := 0
	for _, it := range side {
		if it.frag == nil {
			continue
		}
		chars = append(chars, len([]rune(it.frag.text())))
		if it.x1-it.x0 >= 0.6*width {
			wide++
		}
	}
	if len(chars) == 0 {
		return true
	}
	sort.Ints(chars)
	return chars[len(chars)/2] >= 20 && 2*wide >= len(chars)
}

func medianSize(items []item) float64 {
	var sizes []float64
	for _, it := range items {
		if it.frag != nil {
			sizes = append(sizes, it.frag.size)
		}
	}
	if len(sizes) == 0 {
		return 0
	}
	sort.Float64s(sizes)
	return sizes[len(sizes)/2]
}

// horizontalCut splits the items at their widest horizontal gap.
func horizontalCut(items []item) (top, bottom []item, ok bool) {
	sorted := append([]item(nil), items...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].top < sorted[j].top })

	reach := sorted[0].bottom
	cut, bestGap := 0.0, 0.0
	for _, it := range sorted[1:] {
		if gap := it.top - reach; gap > bestGap {
			cut, bestGap = reach, gap
		}
		reach = math.Max(reach, it.bottom)
	}
	if bestGap <= 0 {
		return nil, nil, false
	}
	for _, it := range items {
		if it.bottom <= cut {
			top = append(top, it)
		} else {
			bottom = append(bottom, it)
		}
	}
	return top, bottom, true
}
