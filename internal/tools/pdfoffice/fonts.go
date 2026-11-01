package pdfoffice

import (
	"regexp"
	"strings"
)

// fontStyle is a font name from a PDF translated to what Word and
// PowerPoint understand.
type fontStyle struct {
	family string
	bold   bool
	italic bool
}

var (
	subsetPrefix = regexp.MustCompile(`^[A-Z]{6}\+`)
	// Names that identify nothing: F1, TT0, C2_0, g_d0_f1…
	opaqueFont = regexp.MustCompile(`(?i)^(f|t|tt|c|r|g_d)\d[\w]*$`)
	camelBreak = regexp.MustCompile(`([a-z])([A-Z])`)
	// The abbreviations PostScript names use for a style: Medi and Demi in
	// URW fonts, ReguItal, BdIt, BookObl… pdf.js cannot help here: for an
	// embedded font its bold and italic flags are always false.
	boldStyle   = regexp.MustCompile(`(?i)bold|black|heavy|demi|bd|medi($|[^u])`)
	italicStyle = regexp.MustCompile(`(?i)ital|obl|slant|kursiv|cursive|It$`)
)

const (
	serifFamily = "Times New Roman"
	sansFamily  = "Arial"
	monoFamily  = "Courier New"
)

// knownFamilies maps a compact lowercase name to the installed family.
// PostScript-only names have to land on a family that Office and
// LibreOffice actually have, or the text falls back to a random font. Free
// clones go to the font they copy the metrics of: it is the name both Word
// and LibreOffice know, the latter through its own replacement table.
var knownFamilies = map[string]string{
	"arial":           sansFamily,
	"arimo":           sansFamily,
	"helvetica":       sansFamily,
	"helveticaneue":   sansFamily,
	"liberationsans":  sansFamily,
	"nimbussans":      sansFamily,
	"nimbussansl":     sansFamily,
	"nimbussanl":      sansFamily,
	"texgyreheros":    sansFamily,
	"timesnewroman":   serifFamily,
	"times":           serifFamily,
	"tinos":           serifFamily,
	"liberationserif": serifFamily,
	"nimbusroman":     serifFamily,
	"nimbusromno":     serifFamily,
	"nimbusromno9l":   serifFamily,
	"texgyretermes":   serifFamily,
	"courier":         monoFamily,
	"couriernew":      monoFamily,
	"cousine":         monoFamily,
	"liberationmono":  monoFamily,
	"nimbusmono":      monoFamily,
	"nimbusmonl":      monoFamily,
	"texgyrecursor":   monoFamily,
	"carlito":         "Calibri",
	"caladea":         "Cambria",
	"palatino":        "Palatino Linotype",
	"urwpalladiol":    "Palatino Linotype",
	"texgyrepagella":  "Palatino Linotype",
	"comicsansms":     "Comic Sans MS",
	"trebuchetms":     "Trebuchet MS",
	"dejavusans":      "DejaVu Sans",
	"dejavuserif":     "DejaVu Serif",
	"dejavusansmono":  "DejaVu Sans Mono",
}

// familyPrefixes covers the families that put their design size and
// variant in the name: LMRoman12, LMRomanSlant10, LMMathItalic12…
var familyPrefixes = []struct {
	prefix, family string
}{
	{"lmroman", serifFamily},
	{"lmmath", serifFamily},
	{"lmsans", sansFamily},
	{"lmmono", monoFamily},
}

// texFamilies covers the Computer Modern names LaTeX embeds, where the
// style lives in the prefix instead of a suffix (CMBX12, CMTI10…).
var texFamilies = []struct {
	prefix string
	style  fontStyle
}{
	{"cmbx", fontStyle{family: serifFamily, bold: true}},
	{"sfbx", fontStyle{family: serifFamily, bold: true}},
	{"cmti", fontStyle{family: serifFamily, italic: true}},
	{"sfti", fontStyle{family: serifFamily, italic: true}},
	{"cmmi", fontStyle{family: serifFamily, italic: true}},
	{"cmsl", fontStyle{family: serifFamily, italic: true}},
	{"cmtt", fontStyle{family: monoFamily}},
	{"sftt", fontStyle{family: monoFamily}},
	{"cmss", fontStyle{family: sansFamily}},
	{"sfss", fontStyle{family: sansFamily}},
	{"cmr", fontStyle{family: serifFamily}},
	{"sfrm", fontStyle{family: serifFamily}},
	{"cmsy", fontStyle{family: serifFamily}},
	{"cmex", fontStyle{family: serifFamily}},
}

// parseFont turns a PostScript name ("ABCDEF+Arial-BoldItalicMT") into a
// family plus the style its name implies. generic picks the fallback
// when the name is useless, as in many subset fonts.
func parseFont(raw, generic string) fontStyle {
	name := subsetPrefix.ReplaceAllString(strings.TrimSpace(raw), "")
	// Tesseract's invisible font says nothing of how the scan looks, and
	// its monospaced metrics would make the text far wider than the page's.
	if strings.HasPrefix(strings.ToLower(name), "glyphless") {
		return fontStyle{family: serifFamily}
	}
	if len(name) < 3 || opaqueFont.MatchString(name) {
		return fontStyle{family: genericFamily(generic)}
	}

	lower := strings.ToLower(name)
	for _, tex := range texFamilies {
		if strings.HasPrefix(lower, tex.prefix) && isTexSize(lower[len(tex.prefix):]) {
			return tex.style
		}
	}

	base, style := name, ""
	if i := strings.IndexAny(name, "-,"); i > 0 {
		base, style = name[:i], name[i+1:]
	}
	// The family part only counts in full ("ArialBold"), since abbreviations
	// could be mere letters of its name ("Obliqua", "Bdoni").
	lowerBase := strings.ToLower(base)
	return fontStyle{
		family: familyName(base, style),
		bold:   strings.Contains(lowerBase, "bold") || boldStyle.MatchString(style),
		italic: strings.Contains(lowerBase, "italic") || strings.Contains(lowerBase, "oblique") ||
			strings.Contains(lowerBase, "slant") || italicStyle.MatchString(style),
	}
}

// isTexSize reports whether what follows a TeX prefix is its design
// size: it keeps real families such as "Cmr Custom" out of the table.
func isTexSize(rest string) bool {
	return rest != "" && strings.Trim(rest, "0123456789") == ""
}

func genericFamily(generic string) string {
	switch generic {
	case "serif":
		return serifFamily
	case "monospace":
		return monoFamily
	default:
		return sansFamily
	}
}

// isMonospaced tells code from prose by the font, after parseFont.
func isMonospaced(family string) bool {
	lower := strings.ToLower(family)
	return strings.Contains(lower, "courier") || strings.Contains(lower, "mono") ||
		strings.Contains(lower, "consolas") || strings.Contains(lower, "typewriter")
}

// familyName builds the display family: PostScript leftovers go away and
// the weights that are families of their own ("Calibri Light") stay.
func familyName(base, style string) string {
	base = strings.TrimSpace(base)
	for _, suffix := range []string{"PSMT", "PS", "MT"} {
		trimmed := strings.TrimSuffix(base, suffix)
		if trimmed != "" && trimmed != base {
			base = trimmed
			break
		}
	}
	compact := strings.ToLower(strings.ReplaceAll(base, " ", ""))
	for _, known := range familyPrefixes {
		if strings.HasPrefix(compact, known.prefix) {
			return known.family
		}
	}
	if family, ok := knownFamilies[compact]; ok {
		return family
	}
	if family, ok := knownFamilies[strings.TrimRight(compact, "0123456789")]; ok {
		return family
	}

	family := camelBreak.ReplaceAllString(base, "$1 $2")
	lowerStyle := strings.ToLower(style)
	for _, weight := range []string{"Light", "Thin", "Medium", "Condensed", "Narrow"} {
		if strings.Contains(lowerStyle, strings.ToLower(weight)) && !strings.Contains(family, weight) {
			family += " " + weight
		}
	}
	return family
}
