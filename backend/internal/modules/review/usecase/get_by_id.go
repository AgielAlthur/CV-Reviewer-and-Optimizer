package usecase

import (
	"context"

	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
)

// GetByID returns a previously stored review.
func (i *Impl) GetByID(ctx context.Context, id string) (domain.Review, error) {
	return i.repo.Get(ctx, id)
}
