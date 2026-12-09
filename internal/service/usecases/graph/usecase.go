package graph

import (
	"poc/internal/service/services"
)

type Container interface {
	MakeSemanticGraphService() *services.SemanticGraph
}

type UseCase struct {
	Container Container
}
