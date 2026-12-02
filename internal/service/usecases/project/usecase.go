package project

import (
	"context"
	"poc/internal/domain/models"
)

type UseCase struct{}

func (u UseCase) Init(ctx context.Context) (models.Project, error) {
	return models.Project{}, nil
}
