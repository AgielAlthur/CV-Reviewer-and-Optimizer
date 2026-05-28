package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/anomalyco/resume-reviewer/backend/internal/ai"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
)

// OptimizeCV regenerates an improved resume for a stored review by sending the
// original extracted text plus the review feedback back to the AI.
func (i *Impl) OptimizeCV(ctx context.Context, id string) (string, error) {
	log := i.log.WithField("module", "review").WithField("func", "OptimizeCV").WithField("review_id", id)

	rev, err := i.repo.Get(ctx, id)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(rev.OriginalText) == "" {
		return "", fmt.Errorf("%w: original resume text is not available for this review", domain.ErrInvalidInput)
	}

	req := ai.OptimizeCVRequest{
		Role:               string(rev.Role),
		Level:              string(rev.Level),
		OriginalText:       rev.OriginalText,
		Verdict:            rev.Verdict,
		OverallScore:       rev.OverallScore,
		Breakdown:          rev.Breakdown,
		Strengths:          rev.Strengths,
		Weaknesses:         rev.Weaknesses,
		ActionableFeedback: rev.ActionableFeedback,
	}
	if rev.JDAlignment != nil {
		req.MatchedKeywords = rev.JDAlignment.MatchedKeywords
		req.MissingKeywords = rev.JDAlignment.MissingKeywords
	}

	text, err := i.ai.OptimizeCV(ctx, req)
	if err != nil {
		log.WithError(err).Error("ai optimize failed")
		return "", fmt.Errorf("ai optimize: %w", err)
	}
	text = ai.SanitizeUTF8(strings.TrimSpace(text))
	if text == "" {
		return "", fmt.Errorf("ai returned empty optimized resume")
	}
	log.WithField("chars", len(text)).Info("optimized cv generated")
	return text, nil
}
