package report

import "strings"

// pdfSafe prepares a string for rendering with gofpdf's built-in Latin-1
// fonts (Helvetica/Times/Courier). gofpdf does not transcode UTF-8 to
// Latin-1; it writes the raw bytes, so any codepoint above U+00FF will
// appear in the PDF as mojibake (e.g. "—" renders as "â€"").
//
// We transliterate the small set of Unicode punctuation marks that
// realistically show up in AI-generated resume text into safe ASCII
// equivalents, and strip lightweight markdown emphasis markers that
// would otherwise render as literal characters.
//
// If a future change adds a TrueType Unicode font via pdf.AddUTF8Font,
// this helper can be reduced to just the markdown stripping.
func pdfSafe(s string) string {
	if s == "" {
		return s
	}
	s = pdfUnicodeReplacer.Replace(s)
	s = pdfMarkdownStripper.Replace(s)
	return s
}

// pdfUnicodeReplacer transliterates common non-Latin-1 codepoints to ASCII.
var pdfUnicodeReplacer = strings.NewReplacer(
	// Dashes
	"\u2014", "--", // em dash —
	"\u2013", "-", // en dash –
	"\u2212", "-", // minus sign

	// Smart quotes
	"\u201c", "\"", // left double quote “
	"\u201d", "\"", // right double quote ”
	"\u201e", "\"", // double low-9 quote „
	"\u2033", "\"", // double prime ″
	"\u2018", "'", // left single quote ‘
	"\u2019", "'", // right single quote / apostrophe ’
	"\u201a", "'", // single low-9 quote ‚
	"\u2032", "'", // prime ′

	// Other punctuation
	"\u2026", "...", // ellipsis …
	"\u2022", "-", // bullet •
	"\u2023", "-", // triangular bullet ‣
	"\u25e6", "-", // white bullet ◦
	"\u00b7", "-", // middle dot ·
	"\u2010", "-", // hyphen ‐
	"\u2011", "-", // non-breaking hyphen ‑
	"\u00a0", " ", // non-breaking space
	"\u200b", "", // zero-width space
	"\u200c", "", // zero-width non-joiner
	"\u200d", "", // zero-width joiner
	"\ufeff", "", // BOM / zero-width no-break space

	// Currency / symbols that occasionally appear
	"\u20ac", "EUR", // €
	"\u00a3", "GBP", // £
	"\u00a5", "JPY", // ¥
	"\u2122", "(TM)", // ™
	"\u00ae", "(R)", // ®
	"\u00a9", "(C)", // ©
)

// pdfMarkdownStripper removes lightweight markdown emphasis markers that
// the simple PDF renderer does not interpret. Headings and lists are
// handled upstream by the per-line dispatch in pdf_text.go.
var pdfMarkdownStripper = strings.NewReplacer(
	"**", "",
	"__", "",
	"`", "",
)
