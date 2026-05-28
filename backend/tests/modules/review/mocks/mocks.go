// Package mocks contains test doubles for the review module.
package mocks

import (
	"context"

	"github.com/anomalyco/resume-reviewer/backend/internal/ai"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
	"github.com/anomalyco/resume-reviewer/backend/internal/pdf"
)

// Extractor is a mock pdf.Extractor.
type Extractor struct {
	Doc pdf.Document
	Err error
}

// Extract implements pdf.Extractor.
func (e *Extractor) Extract(_ context.Context, _ []byte) (pdf.Document, error) {
	if e.Err != nil {
		return pdf.Document{}, e.Err
	}
	return e.Doc, nil
}

// AIClient is a mock ai.Client.
type AIClient struct {
	Resp         ai.ScoreResponse
	Err          error
	OptimizeText string
	OptimizeErr  error
}

// Score implements ai.Client.
func (a *AIClient) Score(_ context.Context, _ ai.ScoreRequest) (ai.ScoreResponse, error) {
	if a.Err != nil {
		return ai.ScoreResponse{}, a.Err
	}
	return a.Resp, nil
}

// OptimizeCV implements ai.Client.
func (a *AIClient) OptimizeCV(_ context.Context, _ ai.OptimizeCVRequest) (string, error) {
	if a.OptimizeErr != nil {
		return "", a.OptimizeErr
	}
	return a.OptimizeText, nil
}

// NoopRenderer is a minimal report.Renderer that returns deterministic bytes.
type NoopRenderer struct{}

// RenderMarkdown returns a tiny markdown stub.
func (NoopRenderer) RenderMarkdown(r domain.Review) ([]byte, error) {
	return []byte("# review " + r.ID), nil
}

// RenderPDF returns a fake PDF byte stream.
func (NoopRenderer) RenderPDF(r domain.Review) ([]byte, error) {
	return []byte("%PDF-stub " + r.ID), nil
}

// RenderTextPDF returns a fake PDF byte stream from arbitrary text content.
func (NoopRenderer) RenderTextPDF(content, title string) ([]byte, error) {
	return []byte("%PDF-text-stub " + title), nil
}
