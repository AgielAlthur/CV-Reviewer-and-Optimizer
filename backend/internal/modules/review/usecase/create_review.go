package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/anomalyco/resume-reviewer/backend/internal/ai"
	"github.com/anomalyco/resume-reviewer/backend/internal/analyze"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
	"github.com/google/uuid"
)

// CreateInput is the input to the Create usecase.
type CreateInput struct {
	PDFData        []byte
	Role           domain.Role
	Level          domain.Level
	JobDescription string
}

// Create runs the full pipeline: validate -> extract -> heuristics -> AI score -> persist.
func (i *Impl) Create(ctx context.Context, in CreateInput) (domain.Review, error) {
	log := i.log.WithField("module", "review").WithField("func", "Create")

	if !domain.ValidRole(in.Role) {
		return domain.Review{}, fmt.Errorf("%w: role %q", domain.ErrInvalidInput, in.Role)
	}
	if !domain.ValidLevel(in.Level) {
		return domain.Review{}, fmt.Errorf("%w: level %q", domain.ErrInvalidInput, in.Level)
	}

	maxBytes := i.cfg.MaxUploadMB * 1024 * 1024
	if len(in.PDFData) == 0 {
		return domain.Review{}, fmt.Errorf("%w: empty file", domain.ErrInvalidInput)
	}
	if len(in.PDFData) > maxBytes {
		return domain.Review{}, domain.ErrUploadTooBig
	}

	doc, err := i.extractor.Extract(ctx, in.PDFData)
	if err != nil {
		log.WithError(err).Warn("pdf extract failed")
		return domain.Review{}, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}
	if len(doc.Pages) > i.cfg.MaxPages {
		return domain.Review{}, domain.ErrTooManyPages
	}
	if len(strings.TrimSpace(doc.FullText)) < i.cfg.MinExtractedChars {
		return domain.Review{}, domain.ErrScannedPDF
	}

	signals := analyze.Compute(doc)
	var jdAlignment analyze.JDAlignment
	if strings.TrimSpace(in.JobDescription) != "" {
		jdAlignment = analyze.MatchJD(doc.FullText, in.JobDescription)
	}

	scoreReq := ai.ScoreRequest{
		Role:           string(in.Role),
		Level:          string(in.Level),
		JobDescription: in.JobDescription,
		ResumeText:     doc.FullText,
		Signals:        signals,
		JDAlignment:    jdAlignment,
	}

	resp, err := i.ai.Score(ctx, scoreReq)
	if err != nil {
		log.WithError(err).Error("ai score failed")
		return domain.Review{}, fmt.Errorf("ai scoring: %w", err)
	}

	rev := domain.Review{
		ID:                   "rev_" + uuid.NewString(),
		CreatedAt:            time.Now().UTC(),
		Role:                 in.Role,
		Level:                in.Level,
		OverallScore:         resp.Breakdown.OverallScore(),
		Verdict:              resp.Verdict,
		Breakdown:            resp.Breakdown,
		Strengths:            resp.Strengths,
		Weaknesses:           resp.Weaknesses,
		ActionableFeedback:   resp.ActionableFeedback,
		JDAlignmentNotes:     resp.JDAlignmentNotes,
		DeterministicSignals: signals,
		OriginalText:         doc.FullText,
	}
	if strings.TrimSpace(in.JobDescription) != "" {
		rev.JDAlignment = &jdAlignment
	}

	if err := i.repo.Save(ctx, rev); err != nil {
		log.WithError(err).Error("save review failed")
		return domain.Review{}, fmt.Errorf("save review: %w", err)
	}
	log.WithField("review_id", rev.ID).WithField("score", rev.OverallScore).Info("review created")
	return rev, nil
}
