package usecases

import (
	"context"
	"poc/internal/domain/models"
)

type InitProject struct{}

func (i InitProject) Init(ctx context.Context) (models.Project, error) {
	return models.Project{}, nil
}
