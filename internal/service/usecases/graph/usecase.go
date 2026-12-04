package graph

import (
	"poc/internal/domain/repositories"
	"poc/internal/service/services"
)

type Container interface {
	MakeSemanticGraphRepository() repositories.SemanticGraph
	MakeSemanticGraphService() services.SemanticGraph
}

type UseCase struct {
	Container Container
}
