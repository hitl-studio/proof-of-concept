package repositories

import (
	"context"
	"poc/internal/core/fs"
	"poc/internal/domain/models"
)

type SematicRegistryContainer interface {
	MakeFileManager() *fs.Manager
}

type SematicRegistry struct {
	Container SematicRegistryContainer
}

func (r SematicRegistry) GetRegistry(ctx context.Context) (models.SemanticRegistry, error) {
	return models.SemanticRegistry{}, nil
}

func (r SematicRegistry) GetContext(ctx context.Context, path string) (models.SemanticContext, error) {
	return models.SemanticContext{}, nil
}
