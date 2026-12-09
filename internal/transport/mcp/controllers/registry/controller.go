package registry

import (
	"poc/internal/data/formatters"
	"poc/internal/domain/repositories"
)

type Container interface {
	MakeSemanticRegistryRepository() repositories.SemanticRegistry
	MakeSemanticRegistryFormatter() formatters.SemanticRegistry
}

type Controller struct {
	Container Container
}
