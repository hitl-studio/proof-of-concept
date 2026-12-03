package registry

import (
	"fmt"

	"go.yaml.in/yaml/v4"

	"poc/internal/data/models"
)

func (s Storage) GetRegistry() (models.SemanticRegistry, error) {
	content, err := s.Read()
	if err != nil {
		return nil, fmt.Errorf("read semantic registry: %w", err)
	}

	registry := make(models.SemanticRegistry)
	if len(content) > 0 {
		if err := yaml.Unmarshal(content, &registry); err != nil {
			return nil, fmt.Errorf("decode semantic registry: %w", err)
		}
	}

	return registry, nil
}
