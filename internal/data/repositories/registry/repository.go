package registry

import (
	"context"
	"poc/internal/core/fs"
	"poc/internal/domain/models"
)

type Container interface {
	MakeFileManager() *fs.Manager
}

type Repository struct {
	Container Container
}

func (r Repository) GetRegistry(ctx context.Context) (models.SemanticRegistry, error) {
	return models.SemanticRegistry{}, nil
}

func (r Repository) GetContext(ctx context.Context, path string) (models.SemanticContext, error) {
	return models.SemanticContext{}, nil
}
