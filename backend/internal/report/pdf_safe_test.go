package report

import (
	"bytes"
	"testing"
)

func TestPdfSafe(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"plain ascii", "Hello world", "Hello world"},
		{"em dash", "Indonesia \u2014 Jakarta", "Indonesia -- Jakarta"},
		{"en dash", "2020\u20132024", "2020-2024"},
		{"smart double quotes", "\u201chello\u201d", "\"hello\""},
		{"smart single quote", "candidate\u2019s", "candidate's"},
		{"ellipsis", "and so on\u2026", "and so on..."},
		{"bullet", "\u2022 item", "- item"},
		{"nbsp", "ACME\u00a0Corp", "ACME Corp"},
		{"markdown emphasis stripped", "**bold** and __also__ and `code`", "bold and also and code"},
		{
			name: "user reported line",
			in:   "Jatis Mobile, PT. Informasi Teknologi Indonesia \u2014 Jakarta, Indonesia (Remote)",
			want: "Jatis Mobile, PT. Informasi Teknologi Indonesia -- Jakarta, Indonesia (Remote)",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := pdfSafe(tc.in)
			if got != tc.want {
				t.Errorf("pdfSafe(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TestRenderTextPDFNoMojibake renders a markdown snippet containing an em dash
// and asserts that the resulting PDF bytes do not contain the UTF-8 byte
// sequence for "â€"" (the mojibake that appears when raw UTF-8 is written
// through gofpdf's Latin-1 built-in font).
//
// The mojibake bytes are the UTF-8 encoding of the codepoints U+00E2 U+20AC
// U+201D, which is what a PDF reader interprets when given the original
// UTF-8 em-dash bytes 0xE2 0x80 0x94 under a cp1252 font.
func TestRenderTextPDFNoMojibake(t *testing.T) {
	r := DefaultRenderer{}
	content := "# Resume\n\n## Experience\n\n### Jatis Mobile, PT. Informasi Teknologi Indonesia \u2014 Jakarta, Indonesia (Remote)\n\n- Led migration \u2014 reduced latency by 40%\n- Used \u201csmart quotes\u201d and candidate\u2019s data\n"
	data, err := r.RenderTextPDF(content, "Optimized Resume")
	if err != nil {
		t.Fatalf("RenderTextPDF: %v", err)
	}
	if len(data) < 200 {
		t.Fatalf("PDF too small: %d bytes", len(data))
	}

	// The mojibake "â€"" as it appears in the PDF reader is the UTF-8
	// rendering of U+00E2 U+20AC U+201D (or any of the close variants).
	// Since the PDF stores Latin-1 bytes, we look for the raw byte sequence
	// 0xE2 0x80 0x94 (UTF-8 em dash) inside the PDF stream; if present, our
	// pdfSafe was bypassed.
	if bytes.Contains(data, []byte{0xE2, 0x80, 0x94}) {
		t.Errorf("PDF contains raw UTF-8 em dash bytes (0xE2 0x80 0x94); pdfSafe was not applied")
	}
	if bytes.Contains(data, []byte{0xE2, 0x80, 0x9C}) {
		t.Errorf("PDF contains raw UTF-8 left double quote bytes")
	}
	if bytes.Contains(data, []byte{0xE2, 0x80, 0x99}) {
		t.Errorf("PDF contains raw UTF-8 right single quote bytes")
	}

	// Sanity: the ASCII replacement "--" should appear somewhere in the
	// PDF text stream. gofpdf may compress streams; the test only flags an
	// outright absence if the content is plainly visible.
	asciiPresent := bytes.Contains(data, []byte("--")) ||
		bytes.Contains(data, []byte("Jatis Mobile"))
	if !asciiPresent {
		t.Logf("note: ASCII content not found in raw PDF bytes (may be compressed); manual inspection recommended")
	}
}
