// Package review wires the review module via fx.
package review

import (
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/delivery/rest"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/repository"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/usecase"
	"go.uber.org/fx"
)

// Module is the fx module for the review feature.
var Module = fx.Module("review",
	fx.Provide(
		// Repository
		fx.Annotate(
			repository.NewMemoryRepository,
			fx.As(new(repository.Repository)),
		),
		// Usecase
		fx.Annotate(
			usecase.New,
			fx.As(new(usecase.UseCase)),
		),
		// Handler
		rest.NewHandler,
	),
)
