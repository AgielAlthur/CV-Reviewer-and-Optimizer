package report

import (
	"bytes"
	"strings"

	"github.com/jung-kurt/gofpdf"
)

// RenderTextPDF renders arbitrary plain/markdown text into an A4 PDF.
//
// It applies lightweight markdown-aware formatting (headings, bullets, blank
// lines) but otherwise preserves the text as-is. It is intentionally simple:
// designed for AI-generated optimized resumes, not a full markdown engine.
//
// All text is funneled through pdfSafe before reaching gofpdf so that
// Unicode punctuation (em/en dashes, smart quotes, ellipsis, bullets, etc.)
// is transliterated to ASCII. gofpdf's built-in fonts are Latin-1 only;
// passing raw UTF-8 would render as mojibake (e.g. "—" -> "â€"").
func (DefaultRenderer) RenderTextPDF(content, title string) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()

	if strings.TrimSpace(title) != "" {
		pdf.SetFont("Helvetica", "B", 16)
		pdf.MultiCell(0, 9, pdfSafe(title), "", "L", false)
		pdf.Ln(2)
	}

	pdf.SetFont("Helvetica", "", 10)

	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimRight(raw, " \t\r")

		if line == "" {
			pdf.Ln(3)
			continue
		}

		switch {
		case strings.HasPrefix(line, "# "):
			pdf.Ln(1)
			pdf.SetFont("Helvetica", "B", 16)
			pdf.MultiCell(0, 8, pdfSafe(strings.TrimPrefix(line, "# ")), "", "L", false)
			pdf.SetFont("Helvetica", "", 10)
		case strings.HasPrefix(line, "## "):
			pdf.Ln(2)
			pdf.SetFont("Helvetica", "B", 13)
			pdf.SetTextColor(30, 30, 30)
			text := pdfSafe(strings.TrimPrefix(line, "## "))
			pdf.MultiCell(0, 7, text, "", "L", false)
			pdf.SetDrawColor(180, 180, 180)
			x, y := pdf.GetX(), pdf.GetY()
			pdf.Line(x, y, x+180, y)
			pdf.Ln(1)
			pdf.SetTextColor(0, 0, 0)
			pdf.SetFont("Helvetica", "", 10)
		case strings.HasPrefix(line, "### "):
			pdf.Ln(1)
			pdf.SetFont("Helvetica", "B", 11)
			pdf.MultiCell(0, 6, pdfSafe(strings.TrimPrefix(line, "### ")), "", "L", false)
			pdf.SetFont("Helvetica", "", 10)
		case strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* "):
			pdf.Cell(5, 5, "-")
			body := line[2:]
			pdf.MultiCell(0, 5, " "+pdfSafe(body), "", "L", false)
		default:
			pdf.MultiCell(0, 5, pdfSafe(line), "", "L", false)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
