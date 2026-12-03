package registry

import (
	"poc/internal/data/mappers"
	"poc/internal/data/storages"
)

type Container interface {
	MakeRegistryStorage() (*storages.SemanticRegistry, error)
	MakeSemanticRegistryMapper() mappers.SemanticRegistry
}

type Repository struct {
	Container Container
}
