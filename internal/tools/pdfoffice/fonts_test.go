package pdfoffice

import "testing"

func TestParseFont(t *testing.T) {
	tests := []struct {
		raw, generic string
		want         fontStyle
	}{
		{"ABCDEF+NimbusRomNo9L-Regu", "sans-serif", fontStyle{family: "Times New Roman"}},
		{"NimbusRomNo9L-ReguItal", "", fontStyle{family: "Times New Roman", italic: true}},
		{"NimbusRomNo9L-Medi", "", fontStyle{family: "Times New Roman", bold: true}},
		{"NimbusRomNo9L-Regu-Slant_167", "", fontStyle{family: "Times New Roman", italic: true}},
		{"Arial-BoldItalicMT", "", fontStyle{family: "Arial", bold: true, italic: true}},
		{"Calibri,Bold", "", fontStyle{family: "Calibri", bold: true}},
		{"LiberationSerif", "", fontStyle{family: "Times New Roman"}},
		{"Carlito", "", fontStyle{family: "Calibri"}},
		{"F1", "serif", fontStyle{family: "Times New Roman"}},
		{"g_d0_f1", "monospace", fontStyle{family: "Courier New"}},
		{"", "sans-serif", fontStyle{family: "Arial"}},
		// Tesseract's layer declares itself monospaced: a regression, it
		// came out far wider than the page.
		{"GlyphLessFont", "monospace", fontStyle{family: "Times New Roman"}},
	}
	for _, tt := range tests {
		if got := parseFont(tt.raw, tt.generic); got != tt.want {
			t.Errorf("parseFont(%q, %q) = %+v, want %+v", tt.raw, tt.generic, got, tt.want)
		}
	}
}

func TestParseFontStyleWords(t *testing.T) {
	if s := parseFont("Roboto-Medium", ""); s.bold {
		t.Errorf("Medium is not bold: %+v", s)
	}
	if s := parseFont("LMRoman10-Bold", ""); !s.bold {
		t.Errorf("LMRoman10-Bold: %+v", s)
	}
	if s := parseFont("CMBX12", ""); !s.bold {
		t.Errorf("CMBX12: %+v", s)
	}
	if s := parseFont("CMTI10", ""); !s.italic {
		t.Errorf("CMTI10: %+v", s)
	}
}

func TestIsMonospaced(t *testing.T) {
	for family, want := range map[string]bool{"Courier New": true, "Times New Roman": false, "Arial": false} {
		if got := isMonospaced(family); got != want {
			t.Errorf("isMonospaced(%q) = %v", family, got)
		}
	}
}
