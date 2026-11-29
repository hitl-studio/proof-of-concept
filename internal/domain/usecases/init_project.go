package usecases

import (
	"context"

	"poc/internal/domain/models"
)

// InitializeProjectUseCase prepares a project and its current working state.
type InitProject interface {
	// Initialize prepares and returns the current project.
	Init(ctx context.Context) (models.Project, error)
}
