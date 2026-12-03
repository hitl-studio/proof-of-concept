package mappers

import (
	"sort"

	data "poc/internal/data/models"
	domain "poc/internal/domain/models"
)

type SemanticRegistry struct{}

func (SemanticRegistry) ToDomain(registry data.SemanticRegistry) domain.SemanticRegistry {
	paths := make([]string, 0, len(registry))
	for path := range registry {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	contexts := make([]domain.SemanticContext, 0, len(paths))
	for _, path := range paths {
		contexts = append(contexts, domain.SemanticContext{
			Path:        path,
			Description: registry[path],
		})
	}

	return domain.SemanticRegistry{Context: contexts}
}
