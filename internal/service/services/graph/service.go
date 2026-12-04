package graph

import "poc/internal/domain/repositories"

type Container interface {
	MakeSemanticGraphRepository() repositories.SemanticGraph
}

type Service struct {
	Container Container
}
