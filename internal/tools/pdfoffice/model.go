package pdfoffice

import (
	"strings"
	"unicode/utf8"
)

// Page is what the frontend extracts from one PDF page with pdf.js.
// Coordinates are PDF points in display orientation, with the origin at
// the top-left corner of the page.
type Page struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Runs   []Run   `json:"runs"`
	Images []Image `json:"images"`
	// Background is the page rendered without its text and without the
	// figures listed in Images. PowerPoint only; empty when nothing but
	// a plain color is left.
	Background []byte `json:"background,omitempty"`
	// BackgroundColor is the page color as RRGGBB; empty means white.
	BackgroundColor string `json:"backgroundColor,omitempty"`

	backgroundFile string
}

// readableRuns leaves out the text nobody can see, which a reader would
// not expect to find in the Office file, unless that text is the page's
// OCR layer: then it is all there is to edit.
func (p *Page) readableRuns() []Run {
	hidden, total := 0, 0
	for _, r := range p.Runs {
		n := utf8.RuneCountInString(strings.TrimSpace(r.Text))
		total += n
		if r.Hidden {
			hidden += n
		}
	}
	if 2*hidden >= total {
		return p.Runs
	}
	runs := make([]Run, 0, len(p.Runs))
	for _, r := range p.Runs {
		if !r.Hidden {
			runs = append(runs, r)
		}
	}
	return runs
}

// Run is a piece of text drawn with one font at one position.
type Run struct {
	Text string `json:"text"`
	// X and Y locate the start of the baseline.
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Width float64 `json:"width"`
	Size  float64 `json:"size"`
	// Angle is clockwise, in degrees.
	Angle float64 `json:"angle,omitempty"`
	// Font is the PostScript name in the PDF, Generic its CSS generic
	// family ("serif", "sans-serif" or "monospace").
	Font    string `json:"font,omitempty"`
	Generic string `json:"generic,omitempty"`
	Bold    bool   `json:"bold,omitempty"`
	Italic  bool   `json:"italic,omitempty"`
	// Color is RRGGBB; empty means black.
	Color string `json:"color,omitempty"`
	// Hidden is text that paints no pixels: an OCR layer, or text
	// covered by something drawn later. See Page.readableRuns.
	Hidden bool `json:"hidden,omitempty"`
}

// Image is a picture or vector figure cropped from the rendered page.
type Image struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	// Data holds PNG or JPEG bytes; Wails transports them as base64.
	Data []byte `json:"data,omitempty"`

	file string
}
