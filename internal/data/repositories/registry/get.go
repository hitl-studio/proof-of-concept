package registry

import (
	"context"
	"fmt"
	"poc/internal/domain/models"
)

func (r Repository) GetRegistry(ctx context.Context) (models.SemanticRegistry, error) {
	storage, err := r.Container.MakeRegistryStorage()
	if err != nil {
		return models.SemanticRegistry{}, fmt.Errorf("make registry storage: %w", err)
	}

	registry, err := storage.GetRegistry()
	if err != nil {
		return models.SemanticRegistry{}, fmt.Errorf("get semantic registry: %w", err)
	}

	return r.Container.MakeSemanticRegistryMapper().ToDomain(registry), nil
}

func (r Repository) GetContext(ctx context.Context, path string) (models.SemanticContext, error) {
	registry, err := r.GetRegistry(ctx)
	if err != nil {
		return models.SemanticContext{}, err
	}

	for _, semanticContext := range registry.Context {
		if semanticContext.Path == path {
			return semanticContext, nil
		}
	}

	return models.SemanticContext{}, fmt.Errorf("semantic context %q not found", path)
}
