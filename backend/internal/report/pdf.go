package report

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
	"github.com/jung-kurt/gofpdf"
)

// RenderPDF renders a review to a simple A4 PDF using gofpdf (pure Go).
func (DefaultRenderer) RenderPDF(r domain.Review) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 15)
	pdf.AddPage()

	// Title
	pdf.SetFont("Helvetica", "B", 18)
	pdf.Cell(0, 10, "Resume Review")
	pdf.Ln(10)

	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(100, 100, 100)
	pdf.Cell(0, 5, fmt.Sprintf("ID: %s   |   Created: %s", r.ID, r.CreatedAt.Format("2006-01-02 15:04 MST")))
	pdf.Ln(5)
	pdf.Cell(0, 5, fmt.Sprintf("Role: %s   |   Level: %s", r.Role, r.Level))
	pdf.Ln(10)
	pdf.SetTextColor(0, 0, 0)

	// Overall score
	pdf.SetFont("Helvetica", "B", 28)
	pdf.Cell(0, 14, fmt.Sprintf("Overall Score: %d / 100", r.OverallScore))
	pdf.Ln(14)

	if r.Verdict != "" {
		pdf.SetFont("Helvetica", "I", 11)
		pdf.MultiCell(0, 6, pdfSafe(r.Verdict), "", "L", false)
		pdf.Ln(2)
	}

	section(pdf, "Breakdown")
	pdf.SetFont("Helvetica", "", 11)
	rows := [][2]string{
		{"Impact & Quantified Achievements", fmt.Sprint(r.Breakdown.Impact)},
		{"Skills / JD Match", fmt.Sprint(r.Breakdown.SkillsMatch)},
		{"Experience Relevance & Progression", fmt.Sprint(r.Breakdown.ExperienceRelevance)},
		{"Clarity & Writing", fmt.Sprint(r.Breakdown.Clarity)},
		{"ATS Friendliness", fmt.Sprint(r.Breakdown.ATSFriendliness)},
		{"Structure & Length", fmt.Sprint(r.Breakdown.StructureLength)},
	}
	for _, row := range rows {
		pdf.CellFormat(140, 7, row[0], "B", 0, "L", false, 0, "")
		pdf.CellFormat(40, 7, row[1], "B", 1, "R", false, 0, "")
	}
	pdf.Ln(4)

	if len(r.Strengths) > 0 {
		section(pdf, "Strengths")
		bulletList(pdf, r.Strengths)
	}
	if len(r.Weaknesses) > 0 {
		section(pdf, "Weaknesses")
		bulletList(pdf, r.Weaknesses)
	}

	if len(r.ActionableFeedback) > 0 {
		section(pdf, "Actionable Feedback")
		for _, it := range r.ActionableFeedback {
			pdf.SetFont("Helvetica", "B", 11)
			pdf.MultiCell(0, 6, pdfSafe(it.Section), "", "L", false)
			pdf.SetFont("Helvetica", "B", 10)
			pdf.Cell(20, 5, "Issue:")
			pdf.SetFont("Helvetica", "", 10)
			pdf.MultiCell(0, 5, pdfSafe(it.Issue), "", "L", false)
			pdf.SetFont("Helvetica", "B", 10)
			pdf.Cell(20, 5, "Suggestion:")
			pdf.SetFont("Helvetica", "", 10)
			pdf.MultiCell(0, 5, pdfSafe(it.Suggestion), "", "L", false)
			if strings.TrimSpace(it.ExampleRewrite) != "" {
				pdf.SetFont("Helvetica", "BI", 10)
				pdf.Cell(20, 5, "Rewrite:")
				pdf.SetFont("Helvetica", "I", 10)
				pdf.MultiCell(0, 5, pdfSafe(it.ExampleRewrite), "", "L", false)
			}
			pdf.Ln(2)
		}
	}

	if r.JDAlignment != nil {
		section(pdf, "Job Description Alignment")
		pdf.SetFont("Helvetica", "", 11)
		pdf.MultiCell(0, 6, fmt.Sprintf("Coverage: %.0f%%", r.JDAlignment.Coverage*100), "", "L", false)
		if len(r.JDAlignment.MatchedKeywords) > 0 {
			pdf.MultiCell(0, 6, "Matched: "+strings.Join(r.JDAlignment.MatchedKeywords, ", "), "", "L", false)
		}
		if len(r.JDAlignment.MissingKeywords) > 0 {
			pdf.MultiCell(0, 6, "Missing: "+strings.Join(r.JDAlignment.MissingKeywords, ", "), "", "L", false)
		}
		if r.JDAlignmentNotes != "" {
			pdf.SetFont("Helvetica", "I", 10)
			pdf.MultiCell(0, 5, pdfSafe(r.JDAlignmentNotes), "", "L", false)
		}
	}

	section(pdf, "Deterministic Signals")
	pdf.SetFont("Helvetica", "", 10)
	s := r.DeterministicSignals
	lines := []string{
		fmt.Sprintf("Pages: %d   Words: %d   Bullets: %d", s.PageCount, s.WordCount, s.BulletCount),
		fmt.Sprintf("Quantified bullets: %.0f%%   Strong action verbs: %.0f%%", s.QuantifiedBulletRatio*100, s.StrongActionVerbRatio*100),
		fmt.Sprintf("Suspected multi-column: %v", s.SuspectedMultiColumn),
	}
	if len(s.DetectedSections) > 0 {
		lines = append(lines, "Detected sections: "+strings.Join(s.DetectedSections, ", "))
	}
	if len(s.PIIFlags) > 0 {
		lines = append(lines, "PII flags: "+strings.Join(s.PIIFlags, ", "))
	}
	for _, l := range lines {
		pdf.MultiCell(0, 5, l, "", "L", false)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func section(pdf *gofpdf.Fpdf, title string) {
	pdf.Ln(2)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.SetTextColor(30, 30, 30)
	pdf.Cell(0, 8, title)
	pdf.Ln(8)
	pdf.SetDrawColor(180, 180, 180)
	x, y := pdf.GetX(), pdf.GetY()
	pdf.Line(x, y, x+180, y)
	pdf.Ln(2)
	pdf.SetTextColor(0, 0, 0)
}

func bulletList(pdf *gofpdf.Fpdf, items []string) {
	pdf.SetFont("Helvetica", "", 11)
	for _, it := range items {
		pdf.Cell(5, 6, "-")
		pdf.MultiCell(0, 6, " "+pdfSafe(it), "", "L", false)
	}
	pdf.Ln(2)
}
