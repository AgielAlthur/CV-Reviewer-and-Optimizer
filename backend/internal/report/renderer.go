// Package report renders Review records to Markdown or PDF.
package report

import "github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"

// Renderer renders a review into a downloadable artifact.
type Renderer interface {
	RenderMarkdown(rev domain.Review) ([]byte, error)
	RenderPDF(rev domain.Review) ([]byte, error)
	// RenderTextPDF renders arbitrary plain/markdown text into a PDF using the
	// same gofpdf engine. Intended for AI-generated optimized resumes.
	RenderTextPDF(content, title string) ([]byte, error)
}
