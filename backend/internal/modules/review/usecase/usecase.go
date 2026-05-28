// Package usecase contains review module business logic.
package usecase

import (
	"context"

	"github.com/anomalyco/resume-reviewer/backend/internal/ai"
	"github.com/anomalyco/resume-reviewer/backend/internal/config"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/repository"
	"github.com/anomalyco/resume-reviewer/backend/internal/pdf"
	"github.com/anomalyco/resume-reviewer/backend/internal/report"
	"github.com/sirupsen/logrus"
)

// UseCase is the aggregated review module API.
type UseCase interface {
	Create(ctx context.Context, in CreateInput) (domain.Review, error)
	GetByID(ctx context.Context, id string) (domain.Review, error)
	ExportReport(ctx context.Context, id, format string) (data []byte, contentType, filename string, err error)
	OptimizeCV(ctx context.Context, id string) (string, error)
}

// Impl is the concrete implementation.
type Impl struct {
	cfg       *config.Config
	log       *logrus.Logger
	extractor pdf.Extractor
	ai        ai.Client
	repo      repository.Repository
	report    report.Renderer
}

// New constructs a new review usecase.
func New(
	cfg *config.Config,
	log *logrus.Logger,
	extractor pdf.Extractor,
	aiClient ai.Client,
	repo repository.Repository,
	rep report.Renderer,
) *Impl {
	return &Impl{
		cfg:       cfg,
		log:       log,
		extractor: extractor,
		ai:        aiClient,
		repo:      repo,
		report:    rep,
	}
}

// compile-time check.
var _ UseCase = (*Impl)(nil)
